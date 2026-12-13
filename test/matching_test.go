package test

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestMatching_ParameterAndWildcardOnlyPaths reproduces #147.
func TestMatching_ParameterAndWildcardOnlyPaths(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
resources:
  - path: /{id}
    response:
      content: param
  - path: /*
    response:
      content: wildcard
  - path: /literal
    response:
      content: literal
`)

	tests := []struct {
		path     string
		wantBody string
	}{
		{path: "/abc", wantBody: "param"},
		{path: "/a/b/c", wantBody: "wildcard"},
		{path: "/literal", wantBody: "literal"},
	}
	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			status, body := doRequest(t, http.MethodGet, server.URL+tt.path, nil)
			require.Equal(t, http.StatusOK, status)
			require.Equal(t, tt.wantBody, body)
		})
	}
}
