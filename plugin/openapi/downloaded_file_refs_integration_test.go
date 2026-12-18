package openapi

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/imposter-project/imposter-go/pkg/feature"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const downloadedResponseSecret = "top-secret"

func TestDownloadedSwaggerResponseFileReferencePolicy(t *testing.T) {
	parentDir := t.TempDir()
	rootDir := filepath.Join(parentDir, "config")
	outsideDir := filepath.Join(parentDir, "outside")
	require.NoError(t, os.Mkdir(rootDir, 0o755))
	require.NoError(t, os.Mkdir(outsideDir, 0o755))

	responseContents := []byte("description: OK\nexamples:\n  application/json: " + downloadedResponseSecret + "\n")
	outsidePath := filepath.Join(outsideDir, "response.yaml")
	require.NoError(t, os.WriteFile(filepath.Join(rootDir, "response.yaml"), responseContents, 0o600))
	require.NoError(t, os.WriteFile(outsidePath, responseContents, 0o600))
	require.NoError(t, os.Symlink(outsidePath, filepath.Join(rootDir, "escape.yaml")))

	tests := []struct {
		name             string
		reference        string
		environmentValue string
		setEnvironment   bool
		wantErrSubstr    string
		wantSecret       bool
	}{
		{
			name:      "relative reference disabled by default",
			reference: "response.yaml",
		},
		{
			name:             "absolute reference rejected with opt-in",
			reference:        outsidePath,
			environmentValue: "true",
			setEnvironment:   true,
			wantErrSubstr:    "absolute file reference",
		},
		{
			name:             "traversing reference rejected with opt-in",
			reference:        "../outside/response.yaml",
			environmentValue: "true",
			setEnvironment:   true,
			wantErrSubstr:    "escapes the approved root",
		},
		{
			name:             "symbolic link escape rejected with opt-in",
			reference:        "escape.yaml",
			environmentValue: "true",
			setEnvironment:   true,
			wantErrSubstr:    "escapes the approved root",
		},
		{
			name:             "approved relative reference allowed with opt-in",
			reference:        "response.yaml",
			environmentValue: "true",
			setEnvironment:   true,
			wantSecret:       true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			statusCode, body, err := requestDownloadedSwaggerResponse(t, rootDir, tt.reference, tt.environmentValue, tt.setEnvironment)

			if tt.wantSecret {
				require.NoError(t, err)
				assert.Equal(t, http.StatusOK, statusCode)
				assert.Contains(t, body, downloadedResponseSecret)
				return
			}

			assert.NotContains(t, body, downloadedResponseSecret)
			if err != nil {
				assert.NotContains(t, err.Error(), downloadedResponseSecret)
			}
			if tt.wantErrSubstr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErrSubstr)
			}
		})
	}
}

func requestDownloadedSwaggerResponse(t *testing.T, rootDir string, reference string, environmentValue string, setEnvironment bool) (int, string, error) {
	t.Helper()
	feature.Reset()
	t.Cleanup(feature.Reset)
	t.Setenv(flagAllowFileRefs.EnvVar, environmentValue)
	if !setEnvironment {
		require.NoError(t, os.Unsetenv(flagAllowFileRefs.EnvVar))
	}

	spec := fmt.Sprintf(`swagger: "2.0"
info:
  title: Downloaded response reference test
  version: "1"
paths:
  /secret:
    get:
      produces:
        - application/json
      responses:
        '200':
          $ref: %s
`, strconv.Quote(reference))
	serverRequested := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		serverRequested = true
		w.Header().Set("Content-Type", "application/yaml")
		_, _ = w.Write([]byte(spec))
	}))
	defer server.Close()

	store.InitStoreProvider()
	imposterConfig := &config.ImposterConfig{}
	cfg := &config.Config{
		Plugin:    "openapi",
		SpecFile:  server.URL + "/swagger.yaml",
		ConfigDir: rootDir,
	}
	handler, err := NewPluginHandler(cfg, imposterConfig)
	require.True(t, serverRequested, "the specification should be downloaded before parsing")
	if err != nil {
		return 0, "", err
	}

	responseState := response.NewResponseState()
	req := httptest.NewRequest(http.MethodGet, "/secret", nil)
	req.Header.Set("Accept", "application/json")
	exch := exchange.NewExchange(req, nil, store.NewRequestStore(), responseState)
	handler.HandleRequest(exch, response.NewProcessor(imposterConfig, rootDir))
	return responseState.StatusCode, string(responseState.Body), nil
}
