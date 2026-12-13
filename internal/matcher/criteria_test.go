package matcher

import (
	"testing"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestHasCriteria(t *testing.T) {
	plain := map[string]config.MatcherUnmarshaler{"k": {Matcher: config.StringMatcher("v")}}
	expressions := []config.ExpressionMatchCondition{{Expression: "${context.request.path}"}}
	bodyConditions := []config.BodyMatchCondition{{MatchCondition: config.MatchCondition{Value: "x"}}}

	tests := []struct {
		name    string
		matcher config.RequestMatcher
		want    bool
	}{
		{name: "nothing declared", matcher: config.RequestMatcher{}, want: false},
		{name: "empty body matcher", matcher: config.RequestMatcher{RequestBody: config.RequestBody{BodyMatchCondition: &config.BodyMatchCondition{}}}, want: false},
		{name: "method", matcher: config.RequestMatcher{Method: "GET"}, want: true},
		{name: "path", matcher: config.RequestMatcher{Path: "/{id}"}, want: true},
		{name: "query params", matcher: config.RequestMatcher{QueryParams: plain}, want: true},
		{name: "request headers", matcher: config.RequestMatcher{RequestHeaders: plain}, want: true},
		{name: "form params", matcher: config.RequestMatcher{FormParams: plain}, want: true},
		{name: "path params", matcher: config.RequestMatcher{PathParams: plain}, want: true},
		{name: "single body matcher", matcher: config.RequestMatcher{RequestBody: config.RequestBody{BodyMatchCondition: &config.BodyMatchCondition{JSONPath: "$.a"}}}, want: true},
		{name: "body allOf", matcher: config.RequestMatcher{RequestBody: config.RequestBody{AllOf: bodyConditions}}, want: true},
		{name: "body anyOf", matcher: config.RequestMatcher{RequestBody: config.RequestBody{AnyOf: bodyConditions}}, want: true},
		{name: "allOf", matcher: config.RequestMatcher{AllOf: expressions}, want: true},
		{name: "anyOf", matcher: config.RequestMatcher{AnyOf: expressions}, want: true},
		{name: "SOAP operation", matcher: config.RequestMatcher{Operation: "getPet"}, want: true},
		{name: "SOAP action", matcher: config.RequestMatcher{SOAPAction: "getPet"}, want: true},
		{name: "SOAP binding", matcher: config.RequestMatcher{Binding: "PetBinding"}, want: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, HasCriteria(&tt.matcher))
		})
	}
}
