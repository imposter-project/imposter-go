package openapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/stretchr/testify/require"
)

func TestOpenAPIHandler_GeneratedFallbackDoesNotBypassResourceSecurity(t *testing.T) {
	const spec = `openapi: 3.0.0
info:
  title: test
  version: "1"
paths:
  /pets:
    get:
      responses:
        "200":
          description: OK
          content:
            application/json:
              example: {"source": "generated"}
`

	tests := []struct {
		name         string
		resourcePath string
	}{
		{name: "parameter path", resourcePath: "/{id}"},
		{name: "wildcard path", resourcePath: "/*"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			require.NoError(t, os.WriteFile(filepath.Join(dir, "spec.yaml"), []byte(spec), 0644))
			configYAML := fmt.Sprintf(`plugin: openapi
specFile: spec.yaml
resources:
  - path: %s
    security:
      default: Deny
`, tt.resourcePath)
			require.NoError(t, os.WriteFile(filepath.Join(dir, "test-config.yaml"), []byte(configYAML), 0644))

			store.InitStoreProvider()
			imposterConfig := &config.ImposterConfig{}
			configs, err := config.LoadConfig(dir, imposterConfig)
			require.NoError(t, err)
			require.Len(t, configs, 1)

			handler, err := NewPluginHandler(&configs[0], imposterConfig)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodGet, "/pets", nil)
			responseState := response.NewResponseState()
			exch := exchange.NewExchange(req, nil, store.NewRequestStore(), responseState)
			handler.HandleRequest(exch, response.NewProcessor(imposterConfig, dir))

			require.True(t, responseState.Handled)
			require.Equal(t, http.StatusUnauthorized, responseState.StatusCode)
			require.Equal(t, "Unauthorised", string(responseState.Body))
			require.Equal(t, "text/plain", responseState.Headers["Content-Type"])
			require.NotContains(t, string(responseState.Body), "generated")
		})
	}
}
