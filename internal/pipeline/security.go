package pipeline

import (
	"net/http"
	"strings"

	"github.com/imposter-project/imposter-go/internal/config"
	"github.com/imposter-project/imposter-go/internal/exchange"
	"github.com/imposter-project/imposter-go/internal/matcher"
	"github.com/imposter-project/imposter-go/internal/response"
	"github.com/imposter-project/imposter-go/pkg/logger"
)

const (
	securityEffectDeny = "Deny"
)

// securityDeniedResource is attached to the response state when a request
// is rejected by a security section, so that no configured resource is
// treated as having handled the request.
var securityDeniedResource = config.BaseResource{}

// isPermitted reports whether the request satisfies the given security
// section. A satisfied Deny condition always rejects the request; otherwise
// any satisfied Permit condition permits it; otherwise the section's default
// effect applies.
func isPermitted(
	security *config.SecurityConfig,
	exch *exchange.Exchange,
	systemNamespaces map[string]string,
	imposterConfig *config.ImposterConfig,
) bool {
	permitted := false
	for i := range security.Conditions {
		condition := &security.Conditions[i]
		if !isConditionSatisfied(condition, exch, systemNamespaces, imposterConfig) {
			continue
		}
		if strings.EqualFold(condition.Effect, securityEffectDeny) {
			return false
		}
		permitted = true
	}
	if permitted {
		return true
	}
	return !strings.EqualFold(security.Default, securityEffectDeny)
}

// isConditionSatisfied reports whether every header, query parameter and
// form parameter check in the condition matches the request.
func isConditionSatisfied(
	condition *config.SecurityCondition,
	exch *exchange.Exchange,
	systemNamespaces map[string]string,
	imposterConfig *config.ImposterConfig,
) bool {
	conditionMatcher := &config.RequestMatcher{
		RequestHeaders: condition.RequestHeaders,
		QueryParams:    condition.QueryParams,
		FormParams:     condition.FormParams,
	}
	score, _ := matcher.CalculateMatchScore(exch, conditionMatcher, systemNamespaces, imposterConfig)
	return score >= 0
}

// EnforceRootSecurity evaluates a configuration's root security section and
// rejects the request with status 401 when it is not permitted. It returns true
// if the request was rejected.
func EnforceRootSecurity(
	cfg *config.Config,
	imposterConfig *config.ImposterConfig,
	exch *exchange.Exchange,
	respProc response.Processor,
	processResp ResponseHandler,
) bool {
	var systemNamespaces map[string]string
	if cfg.System != nil {
		systemNamespaces = cfg.System.XMLNamespaces
	}
	if processResp == nil {
		processResp = defaultProcessResponse
	}
	return enforceSecurity(cfg.Security, exch, nil, systemNamespaces, imposterConfig, respProc, processResp)
}

// enforceSecurity evaluates the security section, if any, and rejects the
// request with status 401 when it is not permitted. It returns true if the
// request was rejected.
func enforceSecurity(
	security *config.SecurityConfig,
	exch *exchange.Exchange,
	reqMatcher *config.RequestMatcher,
	systemNamespaces map[string]string,
	imposterConfig *config.ImposterConfig,
	respProc response.Processor,
	processResp ResponseHandler,
) bool {
	if security == nil || isPermitted(security, exch, systemNamespaces, imposterConfig) {
		return false
	}

	r := exch.Request.Request
	logger.Infof("request rejected by security conditions - method:%s, path:%s", r.Method, r.URL.Path)

	if reqMatcher == nil {
		reqMatcher = &config.RequestMatcher{}
	}
	// The rejection replaces the response entirely, including anything an
	// earlier interceptor's script set explicitly.
	exch.ResponseState.ClearExplicitFlags()
	processResp(exch, reqMatcher, newUnauthorisedResponse(), respProc)
	exch.ResponseState.HandledWithResource(&securityDeniedResource)
	return true
}

// newUnauthorisedResponse returns the response sent to rejected requests. A
// new value is returned each time, as response processing may modify it.
func newUnauthorisedResponse() *config.Response {
	return &config.Response{
		StatusCode: http.StatusUnauthorized,
		Content:    "Unauthorised",
		Headers: map[string]string{
			"Content-Type": "text/plain",
		},
	}
}
