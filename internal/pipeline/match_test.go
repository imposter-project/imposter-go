package pipeline

import (
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/stretchr/testify/require"
)

func pathResource(path, content string) config.Resource {
	return config.Resource{
		BaseResource: config.BaseResource{
			RequestMatcher: config.RequestMatcher{Path: path},
			Response:       &config.Response{Content: content},
		},
	}
}

func TestRunPipeline_ParameterOnlyPathMatches(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{pathResource("/{id}", "param")}}
	requireContent(t, runTestPipeline(cfg, "/abc", nil, nil), "param")
}

func TestRunPipeline_WildcardOnlyPathMatches(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{pathResource("/*", "wildcard")}}
	requireContent(t, runTestPipeline(cfg, "/a/b/c", nil, nil), "wildcard")
}

func TestRunPipeline_LiteralPathPreferredOverParameter(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{
		pathResource("/{id}", "param"),
		pathResource("/abc", "literal"),
	}}
	requireContent(t, runTestPipeline(cfg, "/abc", nil, nil), "literal")
	requireContent(t, runTestPipeline(cfg, "/xyz", nil, nil), "param")
}

func TestRunPipeline_ParameterPreferredOverWildcard(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{
		pathResource("/*", "wildcard"),
		pathResource("/{id}", "param"),
	}}
	requireContent(t, runTestPipeline(cfg, "/abc", nil, nil), "param")
	requireContent(t, runTestPipeline(cfg, "/a/b", nil, nil), "wildcard")
}

func TestRunPipeline_ParameterOnlyPathDoesNotMatchOtherSegmentCount(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{pathResource("/{id}", "param")}}
	responseState := runTestPipeline(cfg, "/a/b", nil, nil)
	require.False(t, responseState.Handled)
}

func TestRunPipeline_NoCriteriaDoesNotMatch(t *testing.T) {
	cfg := &config.Config{Plugin: "rest", Resources: []config.Resource{
		{BaseResource: config.BaseResource{Response: &config.Response{Content: "anything"}}},
	}}
	responseState := runTestPipeline(cfg, "/abc", nil, nil)
	require.False(t, responseState.Handled)
}

func TestRunPipeline_ParameterOnlyPathInterceptorMatches(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Interceptors: []config.Interceptor{
			{
				BaseResource: config.BaseResource{
					RequestMatcher: config.RequestMatcher{Path: "/{id}"},
					Response:       &config.Response{StatusCode: 403, Content: "intercepted"},
				},
			},
		},
		Resources: []config.Resource{pathResource("/abc", "resource")},
	}
	responseState := runTestPipeline(cfg, "/abc", nil, nil)
	require.True(t, responseState.Handled)
	require.Equal(t, 403, responseState.StatusCode)
	require.Equal(t, "intercepted", string(responseState.Body))
}

func TestRunPipeline_GeneratedFallbackUsedWithoutConfiguredMatch(t *testing.T) {
	cfg := &config.Config{
		Plugin: "rest",
		Resources: []config.Resource{
			{
				BaseResource: config.BaseResource{
					RuntimeGenerated: true,
					RequestMatcher:   config.RequestMatcher{Path: "/abc"},
					Response:         &config.Response{Content: "generated"},
				},
			},
		},
	}

	requireContent(t, runTestPipeline(cfg, "/abc", nil, nil), "generated")
}
