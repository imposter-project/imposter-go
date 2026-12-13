package test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/handler"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/imposter-project/imposter-go/plugin"
	"github.com/stretchr/testify/require"
)

// startServerWithConfig writes the configuration to a temporary directory
// and starts a server using it.
func startServerWithConfig(t *testing.T, configContent string) *httptest.Server {
	t.Helper()
	store.InitStoreProvider()

	tempDir := t.TempDir()
	require.NoError(t, os.WriteFile(filepath.Join(tempDir, "test-config.yaml"), []byte(configContent), 0644))

	imposterConfig := config.LoadImposterConfig()
	configs, err := config.LoadConfig(tempDir, imposterConfig)
	require.NoError(t, err)
	plugins, err := plugin.LoadPlugins(configs, imposterConfig, nil)
	require.NoError(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.HandleRequest(imposterConfig, w, r, plugins)
	}))
	t.Cleanup(server.Close)
	return server
}

// doRequest sends a request with the given headers and returns the status and body.
func doRequest(t *testing.T, method, url string, headers map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, nil)
	require.NoError(t, err)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(body)
}
