package test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestRateLimit_CloseConnectionReleasesCount reproduces #148.
func TestRateLimit_CloseConnectionReleasesCount(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
resources:
  - path: /closing
    concurrency:
      - threshold: 2
        response:
          statusCode: 429
    response:
      fail: CloseConnection
`)

	client := &http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
	for i := 1; i <= 4; i++ {
		req, err := http.NewRequest(http.MethodGet, server.URL+"/closing", nil)
		require.NoError(t, err)
		resp, err := client.Do(req)
		if err == nil {
			resp.Body.Close()
		}
		require.Error(t, err, "request %d should have its connection closed, not receive status %v", i, statusOf(resp))
	}
}

func statusOf(resp *http.Response) int {
	if resp == nil {
		return 0
	}
	return resp.StatusCode
}
