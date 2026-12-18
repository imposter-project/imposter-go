package test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/handler"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/imposter-project/imposter-go/plugin"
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

// TestSecurity_SystemEndpoints verifies that root security protects the
// status and store endpoints, including store mutations (#154).
func TestSecurity_SystemEndpoints(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
security:
  default: Deny
  conditions:
    - effect: Permit
      requestHeaders:
        Authorization: Bearer token123
resources:
  - path: /x
    response:
      content: ok
`)

	storeName := "security-system-endpoints"
	store.DeleteStore(storeName)
	t.Cleanup(func() { store.DeleteStore(storeName) })
	storeURL := server.URL + "/system/store/" + storeName
	authorisedHeaders := map[string]string{"Authorization": "Bearer token123"}

	status, body := doSecurityRequest(t, http.MethodGet, server.URL+"/system/status", "", "", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)

	status, body = doSecurityRequest(t, http.MethodGet, server.URL+"/system/status", "", "", authorisedHeaders)
	require.Equal(t, http.StatusOK, status)
	require.Contains(t, body, `"status":"ok"`)

	status, body = doSecurityRequest(t, http.MethodPost, storeURL, `{"existing":"original","delete-me":"keep"}`, "application/json", authorisedHeaders)
	require.Equal(t, http.StatusOK, status)
	require.Empty(t, body)

	status, body = doSecurityRequest(t, http.MethodGet, storeURL, "", "", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)

	status, body = doSecurityRequest(t, http.MethodGet, storeURL, "", "", authorisedHeaders)
	require.Equal(t, http.StatusOK, status)
	require.JSONEq(t, `{"existing":"original","delete-me":"keep"}`, body)

	status, body = doSecurityRequest(t, http.MethodPost, storeURL, `{"existing":"changed"}`, "application/json", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)

	status, body = doSecurityRequest(t, http.MethodGet, storeURL+"/existing", "", "", authorisedHeaders)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "original", body)

	status, body = doSecurityRequest(t, http.MethodDelete, storeURL+"/delete-me", "", "", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)

	status, body = doSecurityRequest(t, http.MethodGet, storeURL+"/delete-me", "", "", authorisedHeaders)
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, "keep", body)

	status, body = doSecurityRequest(t, http.MethodDelete, storeURL+"/delete-me", "", "", authorisedHeaders)
	require.Equal(t, http.StatusNoContent, status)
	require.Empty(t, body)

	status, _ = doSecurityRequest(t, http.MethodGet, storeURL+"/delete-me", "", "", authorisedHeaders)
	require.Equal(t, http.StatusNotFound, status)
}

// TestSecurity_SystemEndpointsChecksAllConfigurations verifies that a
// permissive configuration does not bypass another configuration's root security.
func TestSecurity_SystemEndpointsChecksAllConfigurations(t *testing.T) {
	imposterConfig := &config.ImposterConfig{}
	configs := []config.Config{
		{Plugin: "rest"},
		{Plugin: "rest", Security: &config.SecurityConfig{Default: "Deny"}},
	}
	plugins, err := plugin.LoadPlugins(configs, imposterConfig, nil)
	require.NoError(t, err)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler.HandleRequest(imposterConfig, w, r, plugins)
	}))
	defer server.Close()

	status, body := doSecurityRequest(t, http.MethodGet, server.URL+"/system/status", "", "", nil)
	require.Equal(t, http.StatusUnauthorized, status)
	require.Equal(t, "Unauthorised", body)
}

// TestSecurity_SystemEndpointFormParams verifies that form parsing during
// security evaluation does not consume the body needed by a store write.
func TestSecurity_SystemEndpointFormParams(t *testing.T) {
	server := startServerWithConfig(t, `plugin: rest
security:
  default: Deny
  conditions:
    - effect: Permit
      requestHeaders:
        Authorization: Bearer token123
    - effect: Permit
      formParams:
        token: valid-token
resources:
  - path: /x
    response:
      content: ok
`)

	storeName := "security-system-endpoint-form"
	store.DeleteStore(storeName)
	t.Cleanup(func() { store.DeleteStore(storeName) })
	itemURL := server.URL + "/system/store/" + storeName + "/item"
	formBody := "token=valid-token&value=original"

	status, body := doSecurityRequest(t, http.MethodPut, itemURL, formBody, "application/x-www-form-urlencoded", nil)
	require.Equal(t, http.StatusCreated, status)
	require.Empty(t, body)

	status, body = doSecurityRequest(t, http.MethodGet, itemURL, "", "", map[string]string{"Authorization": "Bearer token123"})
	require.Equal(t, http.StatusOK, status)
	require.Equal(t, formBody, body)
}

func doSecurityRequest(t *testing.T, method, url, requestBody, contentType string, headers map[string]string) (int, string) {
	t.Helper()
	req, err := http.NewRequest(method, url, strings.NewReader(requestBody))
	require.NoError(t, err)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := http.DefaultClient.Do(req)
	require.NoError(t, err)
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	return resp.StatusCode, string(responseBody)
}
