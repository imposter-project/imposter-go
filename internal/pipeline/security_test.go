package pipeline

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/internal/store"
	"github.com/stretchr/testify/require"
)

// newSecurityTestExchange builds an exchange for a GET request with the given headers.
func newSecurityTestExchange(path string, headers map[string]string) (*exchange.Exchange, *exchange.ResponseState) {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	responseState := response.NewResponseState()
	exch := exchange.NewExchange(req, nil, store.NewRequestStore(), responseState)
	return exch, responseState
}

func headerCondition(effect, header, value string) config.SecurityCondition {
	return config.SecurityCondition{
		Effect: effect,
		RequestHeaders: map[string]config.MatcherUnmarshaler{
			header: {Matcher: config.StringMatcher(value)},
		},
	}
}

func TestIsPermitted(t *testing.T) {
	tests := []struct {
		name     string
		security config.SecurityConfig
		headers  map[string]string
		expected bool
	}{
		{
			name: "default deny, permit condition satisfied",
			security: config.SecurityConfig{
				Default:    "Deny",
				Conditions: []config.SecurityCondition{headerCondition("Permit", "X-Key", "secret")},
			},
			headers:  map[string]string{"X-Key": "secret"},
			expected: true,
		},
		{
			name: "default deny, permit condition not satisfied",
			security: config.SecurityConfig{
				Default:    "Deny",
				Conditions: []config.SecurityCondition{headerCondition("Permit", "X-Key", "secret")},
			},
			expected: false,
		},
		{
			name: "default deny, first of two permit conditions satisfied",
			security: config.SecurityConfig{
				Default: "Deny",
				Conditions: []config.SecurityCondition{
					headerCondition("Permit", "X-A", "1"),
					headerCondition("Permit", "X-B", "1"),
				},
			},
			headers:  map[string]string{"X-A": "1"},
			expected: true,
		},
		{
			name: "default deny, second of two permit conditions satisfied",
			security: config.SecurityConfig{
				Default: "Deny",
				Conditions: []config.SecurityCondition{
					headerCondition("Permit", "X-A", "1"),
					headerCondition("Permit", "X-B", "1"),
				},
			},
			headers:  map[string]string{"X-B": "1"},
			expected: true,
		},
		{
			name: "default deny, neither of two permit conditions satisfied",
			security: config.SecurityConfig{
				Default: "Deny",
				Conditions: []config.SecurityCondition{
					headerCondition("Permit", "X-A", "1"),
					headerCondition("Permit", "X-B", "1"),
				},
			},
			expected: false,
		},
		{
			name:     "default deny, no conditions",
			security: config.SecurityConfig{Default: "Deny"},
			expected: false,
		},
		{
			name:     "default deny is case-insensitive",
			security: config.SecurityConfig{Default: "deny"},
			expected: false,
		},
		{
			name: "default permit, deny condition satisfied",
			security: config.SecurityConfig{
				Default:    "Permit",
				Conditions: []config.SecurityCondition{headerCondition("Deny", "X-Bad", "1")},
			},
			headers:  map[string]string{"X-Bad": "1"},
			expected: false,
		},
		{
			name: "default permit, deny condition not satisfied",
			security: config.SecurityConfig{
				Default:    "Permit",
				Conditions: []config.SecurityCondition{headerCondition("Deny", "X-Bad", "1")},
			},
			expected: true,
		},
		{
			name: "default deny, deny condition satisfied",
			security: config.SecurityConfig{
				Default:    "Deny",
				Conditions: []config.SecurityCondition{headerCondition("Deny", "X-Bad", "1")},
			},
			headers:  map[string]string{"X-Bad": "1"},
			expected: false,
		},
		{
			name: "deny takes precedence over permit",
			security: config.SecurityConfig{
				Default: "Deny",
				Conditions: []config.SecurityCondition{
					headerCondition("Permit", "X-Key", "secret"),
					headerCondition("Deny", "X-Bad", "1"),
				},
			},
			headers:  map[string]string{"X-Key": "secret", "X-Bad": "1"},
			expected: false,
		},
		{
			name: "deny effect is case-insensitive",
			security: config.SecurityConfig{
				Conditions: []config.SecurityCondition{headerCondition("deny", "X-Bad", "1")},
			},
			headers:  map[string]string{"X-Bad": "1"},
			expected: false,
		},
		{
			name: "condition without effect is treated as permit",
			security: config.SecurityConfig{
				Default:    "Deny",
				Conditions: []config.SecurityCondition{headerCondition("", "X-Key", "secret")},
			},
			headers:  map[string]string{"X-Key": "secret"},
			expected: true,
		},
		{
			name:     "no default and no conditions",
			security: config.SecurityConfig{},
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exch, _ := newSecurityTestExchange("/x", tt.headers)
			require.Equal(t, tt.expected, isPermitted(&tt.security, exch, nil, &config.ImposterConfig{}))
		})
	}
}

func TestIsConditionSatisfied_AllChecksRequired(t *testing.T) {
	condition := config.SecurityCondition{
		Effect: "Permit",
		RequestHeaders: map[string]config.MatcherUnmarshaler{
			"X-Key": {Matcher: config.StringMatcher("secret")},
		},
		QueryParams: map[string]config.MatcherUnmarshaler{
			"version": {Matcher: config.StringMatcher("v1")},
		},
	}

	exch, _ := newSecurityTestExchange("/x", map[string]string{"X-Key": "secret"})
	require.False(t, isConditionSatisfied(&condition, exch, nil, &config.ImposterConfig{}))

	exch, _ = newSecurityTestExchange("/x?version=v1", map[string]string{"X-Key": "secret"})
	require.True(t, isConditionSatisfied(&condition, exch, nil, &config.ImposterConfig{}))
}

// runTestPipeline runs the pipeline for a GET request and returns the response state.
func runTestPipeline(cfg *config.Config, path string, headers map[string]string, hooks *ProtocolHooks) *exchange.ResponseState {
	exch, responseState := newSecurityTestExchange(path, headers)
	respProc := response.NewProcessor(&config.ImposterConfig{}, "")
	RunPipeline(cfg, &config.ImposterConfig{}, exch, respProc, hooks)
	return responseState
}

func requireUnauthorised(t *testing.T, responseState *exchange.ResponseState) {
	t.Helper()
	require.True(t, responseState.Handled)
	require.Equal(t, http.StatusUnauthorized, responseState.StatusCode)
	require.Equal(t, "Unauthorised", string(responseState.Body))
	require.Equal(t, "text/plain", responseState.Headers["Content-Type"])
}

func requireContent(t *testing.T, responseState *exchange.ResponseState, content string) {
	t.Helper()
	require.True(t, responseState.Handled)
	require.Equal(t, http.StatusOK, responseState.StatusCode)
	require.Equal(t, content, string(responseState.Body))
}

func TestRunPipeline_ResourceSecurityAppliesOnlyToResource(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/public"},
					Response:       &config.Response{Content: "public"},
				},
			},
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/protected"},
					Response:       &config.Response{Content: "protected"},
				},
				Security: &config.SecurityConfig{
					Default:    "Deny",
					Conditions: []config.SecurityCondition{headerCondition("Permit", "X-Key", "secret")},
				},
			},
		},
	}

	requireContent(t, runTestPipeline(cfg, "/public", nil, nil), "public")
	requireUnauthorised(t, runTestPipeline(cfg, "/protected", nil, nil))
	requireContent(t, runTestPipeline(cfg, "/protected", map[string]string{"X-Key": "secret"}, nil), "protected")
}

func TestRunPipeline_RootAndResourceSecurityBothApply(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Security: &config.SecurityConfig{
			Default:    "Deny",
			Conditions: []config.SecurityCondition{headerCondition("Permit", "X-Root", "1")},
		},
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/protected"},
					Response:       &config.Response{Content: "protected"},
				},
				Security: &config.SecurityConfig{
					Default:    "Deny",
					Conditions: []config.SecurityCondition{headerCondition("Permit", "X-Resource", "1")},
				},
			},
		},
	}

	requireUnauthorised(t, runTestPipeline(cfg, "/protected", map[string]string{"X-Resource": "1"}, nil))
	requireUnauthorised(t, runTestPipeline(cfg, "/protected", map[string]string{"X-Root": "1"}, nil))
	requireContent(t, runTestPipeline(cfg, "/protected", map[string]string{"X-Root": "1", "X-Resource": "1"}, nil), "protected")
}

func TestRunPipeline_RootSecurityRunsBeforeInterceptors(t *testing.T) {
	cfg := &config.Config{
		Plugin:   "rest",
		Security: &config.SecurityConfig{Default: "Deny"},
		Interceptors: []config.Interceptor{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/x"},
					Response:       &config.Response{Content: "interceptor"},
				},
				Continue: true,
			},
		},
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/x"},
					Response:       &config.Response{Content: "resource"},
				},
			},
		},
	}

	var calls []string
	hooks := &ProtocolHooks{
		ProcessResponse: func(e *exchange.Exchange, rm *config.RequestMatcher, resp *config.Response, rp response.Processor) {
			calls = append(calls, resp.Content)
			rp(e, rm, resp)
		},
	}

	responseState := runTestPipeline(cfg, "/x", nil, hooks)
	requireUnauthorised(t, responseState)
	require.Equal(t, []string{"Unauthorised"}, calls, "only the rejection should be processed, through the response hook")
	require.Nil(t, responseState.Resource.Response, "the rejection should not be attributed to a configured resource")
}

func TestRunPipeline_ResourceSecurityRunsBeforeRateLimitAndCapture(t *testing.T) {
	enabled := true
	cfg := &config.Config{
		Plugin: "rest",
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/x"},
					Capture: map[string]config.Capture{
						"captured": {
							Enabled:       &enabled,
							Store:         "request",
							CaptureConfig: config.CaptureConfig{Const: "yes"},
						},
					},
					Response: &config.Response{Content: "resource"},
					Log:      "should not be logged",
				},
				Security: &config.SecurityConfig{Default: "Deny"},
			},
		},
	}

	exch, responseState := newSecurityTestExchange("/x", nil)
	respProc := response.NewProcessor(&config.ImposterConfig{}, "")
	RunPipeline(cfg, &config.ImposterConfig{}, exch, respProc, nil)

	requireUnauthorised(t, responseState)
	captured, _ := exch.RequestStore.GetValue("captured")
	require.Nil(t, captured, "captures must not run for a rejected request")
	require.Empty(t, responseState.Resource.Log, "the protected resource's log must not be emitted")
}

func TestRunPipeline_ResourceSecurityOverridesInterceptorExplicitStatus(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Interceptors: []config.Interceptor{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/x"},
					Steps: []config.Step{
						{Type: config.ScriptStepType, Lang: "javascript", Code: "respond().withStatusCode(201).withContent('from script')"},
					},
				},
				Continue: true,
			},
		},
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/x"},
					Response:       &config.Response{Content: "resource"},
				},
				Security: &config.SecurityConfig{Default: "Deny"},
			},
		},
	}

	requireUnauthorised(t, runTestPipeline(cfg, "/x", nil, nil))
}

// TestRunPipeline_RejectedRequestNotCountedForRateLimit verifies that
// resource-level security is evaluated before rate limiting, so a rejected
// request neither counts as active nor receives the concurrency response.
func TestRunPipeline_RejectedRequestNotCountedForRateLimit(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/limited"},
					Concurrency: []config.ConcurrencyLimit{
						{Threshold: 0, Response: &config.Response{StatusCode: http.StatusTooManyRequests}},
					},
					Response: &config.Response{Content: "resource"},
				},
				Security: &config.SecurityConfig{Default: "Deny"},
			},
		},
	}

	responseState := runTestPipeline(cfg, "/limited", nil, nil)
	requireUnauthorised(t, responseState)
	require.Empty(t, responseState.CleanupFunctions, "a rejected request should not be counted by the rate limiter")
}

func TestRunPipeline_GeneratedFallbackDoesNotBypassResourceSecurity(t *testing.T) {
	tests := []struct {
		name         string
		resourcePath string
		requestPath  string
	}{
		{name: "parameter path", resourcePath: "/{id}", requestPath: "/abc"},
		{name: "wildcard path", resourcePath: "/*", requestPath: "/a/b/c"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				Plugin: "rest",
				Resources: []config.Resource{
					{
						BaseResource: config.BaseResource{
							RequestMatcher: config.RequestMatcher{Path: tt.resourcePath},
							Response:       &config.Response{Content: "configured"},
						},
						Security: &config.SecurityConfig{Default: "Deny"},
					},
					{
						BaseResource: config.BaseResource{
							RuntimeGenerated: true,
							RequestMatcher:   config.RequestMatcher{Method: http.MethodGet},
							Response:         &config.Response{Content: "generated"},
						},
					},
				},
			}

			requireUnauthorised(t, runTestPipeline(cfg, tt.requestPath, nil, nil))
		})
	}
}
