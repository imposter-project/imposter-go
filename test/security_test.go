package test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestSecurity_ResourceLevelAppliesOnlyToResource reproduces #144.
func TestSecurity_ResourceLevelAppliesOnlyToResource(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
resources:
  - path: /public
    response:
      content: public
  - path: /protected
    security:
      default: Deny
      conditions:
        - effect: Permit
          requestHeaders:
            X-Key: secret
    response:
      content: protected
`)

	status, body := doRequest(t, http.MethodGet, server.URL+"/public", nil)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "public", body)

	status, body = doRequest(t, http.MethodGet, server.URL+"/protected", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)

	status, body = doRequest(t, http.MethodGet, server.URL+"/protected", map[string]string{"X-Key": "secret"})
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "protected", body)
}

// TestSecurity_AnyPermitConditionIsSufficient reproduces #145.
func TestSecurity_AnyPermitConditionIsSufficient(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
security:
  default: Deny
  conditions:
    - effect: Permit
      requestHeaders:
        X-A: "1"
    - effect: Permit
      requestHeaders:
        X-B: "1"
resources:
  - path: /x
    response:
      content: ok
`)

	tests := []struct {
		name       string
		headers    map[string]string
		wantStatus int
	}{
		{name: "no headers", wantStatus: http.StatusUnauthorized},
		{name: "X-A only", headers: map[string]string{"X-A": "1"}, wantStatus: http.StatusOK},
		{name: "X-B only", headers: map[string]string{"X-B": "1"}, wantStatus: http.StatusOK},
		{name: "both", headers: map[string]string{"X-A": "1", "X-B": "1"}, wantStatus: http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, _ := doRequest(t, http.MethodGet, server.URL+"/x", tt.headers)
			require.Equal(t, tt.wantStatus, status)
		})
	}
}

// TestSecurity_DenyConditionsEnforced reproduces the first part of #146.
func TestSecurity_DenyConditionsEnforced(t *testing.T) {
	for _, defaultEffect := range []string{"Permit", "Deny"} {
		t.Run("default "+defaultEffect, func(t *testing.T) {
			server := startServerWithConfig(t, `plugin: rest
security:
  default: `+defaultEffect+`
  conditions:
    - effect: Deny
      requestHeaders:
        X-Bad: "1"
resources:
  - path: /x
    response:
      content: ok
`)

			status, _ := doRequest(t, http.MethodGet, server.URL+"/x", map[string]string{"X-Bad": "1"})
			require.Equal(t, http.StatusUnauthorized, status)

			wantWithoutHeader := http.StatusOK
			if defaultEffect == "Deny" {
				wantWithoutHeader = http.StatusUnauthorized
			}
			status, _ = doRequest(t, http.MethodGet, server.URL+"/x", nil)
			require.Equal(t, wantWithoutHeader, status)
		})
	}
}

// TestSecurity_DefaultDenyWithoutConditions reproduces the second part of #146.
func TestSecurity_DefaultDenyWithoutConditions(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
security:
  default: Deny
resources:
  - path: /x
    response:
      content: ok
`)

	status, body := doRequest(t, http.MethodGet, server.URL+"/x", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)
}

// TestSecurity_QueryAndFormParamConditions verifies that query and form
// parameter checks in a condition must all match for it to be satisfied.
func TestSecurity_QueryAndFormParamConditions(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
security:
  default: Deny
  conditions:
    - effect: Permit
      queryParams:
        version: v1
      formParams:
        token: valid-token
resources:
  - path: /x
    method: POST
    response:
      content: ok
`)

	post := func(query, form string) int {
		resp, err := http.Post(server.URL+"/x"+query, "application/x-www-form-urlencoded", strings.NewReader(form))
		require.NoError(t, err)
		defer resp.Body.Close()
		return resp.StatusCode
	}

	require.Equal(t, http.StatusOK, post("?version=v1", "token=valid-token"))
	require.Equal(t, http.StatusUnauthorized, post("?version=v1", "token=wrong"))
	require.Equal(t, http.StatusUnauthorized, post("", "token=valid-token"))
}
