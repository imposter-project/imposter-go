package openapi

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// handleWithSpec writes the specification and a config referring to it to a
// temporary directory, then handles the request with the OpenAPI plugin.
func handleWithSpec(t *testing.T, spec string, req *http.Request) *exchange.ResponseState {
	t.Helper()
	store.InitStoreProvider()

	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "spec.yaml"), []byte(spec), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "test-config.yaml"), []byte("plugin: openapi\nspecFile: spec.yaml\n"), 0644))

	imposterConfig := &config.ImposterConfig{}
	configs, err := config.LoadConfig(dir, imposterConfig)
	require.NoError(t, err)
	require.Len(t, configs, 1)

	handler, err := NewPluginHandler(&configs[0], imposterConfig)
	require.NoError(t, err)

	responseState := response.NewResponseState()
	exch := exchange.NewExchange(req, nil, store.NewRequestStore(), responseState)
	handler.HandleRequest(exch, response.NewProcessor(imposterConfig, dir))
	return responseState
}

func TestNoContentResponses(t *testing.T) {
	tests := []struct {
		name       string
		spec       string
		request    *http.Request
		wantStatus int
	}{
		{
			name: "OpenAPI 3 - 204 without content",
			spec: `openapi: 3.0.0
info:
  title: test
  version: "1"
paths:
  /none:
    delete:
      responses:
        "204":
          description: Deleted
`,
			request:    httptest.NewRequest(http.MethodDelete, "/none", nil),
			wantStatus: http.StatusNoContent,
		},
		{
			name: "OpenAPI 3 - 202 without content, with Accept header",
			spec: `openapi: 3.0.0
info:
  title: test
  version: "1"
paths:
  /jobs:
    post:
      responses:
        "202":
          description: Accepted
        "400":
          description: Bad request
          content:
            application/json:
              schema:
                type: object
`,
			request: func() *http.Request {
				req := httptest.NewRequest(http.MethodPost, "/jobs", nil)
				req.Header.Set("Accept", "application/json")
				return req
			}(),
			wantStatus: http.StatusAccepted,
		},
		{
			name: "Swagger 2.0 - 202 without schema",
			spec: `swagger: "2.0"
info:
  title: test
  version: "1"
paths:
  /jobs:
    post:
      produces:
        - application/json
      responses:
        "202":
          description: Accepted
`,
			request:    httptest.NewRequest(http.MethodPost, "/jobs", nil),
			wantStatus: http.StatusAccepted,
		},
		{
			name: "Swagger 2.0 - 204 without produces",
			spec: `swagger: "2.0"
info:
  title: test
  version: "1"
paths:
  /none:
    delete:
      responses:
        "204":
          description: Deleted
`,
			request:    httptest.NewRequest(http.MethodDelete, "/none", nil),
			wantStatus: http.StatusNoContent,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			responseState := handleWithSpec(t, tt.spec, tt.request)

			assert.True(t, responseState.Handled)
			assert.Equal(t, tt.wantStatus, responseState.StatusCode)
			assert.Empty(t, responseState.Body, "a response without content should have an empty body")
			assert.Empty(t, responseState.Headers["Content-Type"], "a response without content should have no content type")
		})
	}
}

func TestGenerateExampleJSON_NoExampleOrSchema(t *testing.T) {
	got, err := generateExampleJSON(SparseResponse{Examples: map[string]string{}}, defaultExampleName)
	require.NoError(t, err)
	assert.Equal(t, "", got)
}

// TestResourceSecurity verifies that a configured resource's security is
// enforced in the OpenAPI plugin, whose generated interceptors prepare a
// response from the specification before resources are matched, and that
// it does not apply to other operations.
func TestResourceSecurity(t *testing.T) {
	spec := `openapi: 3.0.0
info:
  title: test
  version: "1"
paths:
  /public:
    get:
      responses:
        "200":
          description: OK
          content:
            application/json:
              example: {"visibility": "public"}
  /private:
    get:
      responses:
        "200":
          description: OK
          content:
            application/json:
              example: {"visibility": "private"}
`
	dir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "spec.yaml"), []byte(spec), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(dir, "test-config.yaml"), []byte(`plugin: openapi
specFile: spec.yaml
resources:
  - path: /private
    method: GET
    security:
      default: Deny
      conditions:
        - effect: Permit
          requestHeaders:
            X-Key: secret
`), 0644))

	store.InitStoreProvider()
	imposterConfig := &config.ImposterConfig{}
	configs, err := config.LoadConfig(dir, imposterConfig)
	require.NoError(t, err)
	handler, err := NewPluginHandler(&configs[0], imposterConfig)
	require.NoError(t, err)

	handle := func(path string, headers map[string]string) *exchange.ResponseState {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		for k, v := range headers {
			req.Header.Set(k, v)
		}
		responseState := response.NewResponseState()
		exch := exchange.NewExchange(req, nil, store.NewRequestStore(), responseState)
		handler.HandleRequest(exch, response.NewProcessor(imposterConfig, dir))
		return responseState
	}

	rs := handle("/public", nil)
	assert.Equal(t, http.StatusOK, rs.StatusCode)
	assert.JSONEq(t, `{"visibility": "public"}`, string(rs.Body))

	rs = handle("/private", nil)
	assert.Equal(t, http.StatusUnauthorized, rs.StatusCode)
	assert.Equal(t, "Unauthorised", string(rs.Body))
	assert.Equal(t, "text/plain", rs.Headers["Content-Type"])

	rs = handle("/private", map[string]string{"X-Key": "secret"})
	assert.Equal(t, http.StatusOK, rs.StatusCode)
	assert.JSONEq(t, `{"visibility": "private"}`, string(rs.Body))
}
