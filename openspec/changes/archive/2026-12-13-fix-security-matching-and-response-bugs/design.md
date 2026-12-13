# Design

## Context

See proposal.md for the bugs being fixed. The relevant current state:

- **Security** – `transformSecurityConfig` (`internal/config/security.go`) runs at configuration load and rewrites each `security` block into interceptors: one capturing interceptor per condition, which writes `security_conditionN=met` to the request store, plus a final deny interceptor whose `anyOf` checks that a condition was *not* met. Condition `effect` is ignored, resource-level blocks lose the resource's matching criteria, and a block without conditions produces a deny interceptor with no criteria.
- **Matching** – `RunPipeline` (`internal/pipeline/pipeline.go`) treats a match score of 0 as no match. `CalculateMatchScore` (`internal/matcher/matcher.go`) returns 0 when a path matches only through `{param}` segments or a trailing `*` and nothing else is declared, so such resources and interceptors never match. Interceptors and resources that declare no criteria at all also score 0.
- **Rate limiting** – the decrement is registered in `ResponseState.CleanupFunctions` and run at the end of `WriteToResponseWriter` (`internal/exchange/state.go`). The `Stopped` branch returns early after closing the hijacked connection.
- **OpenAPI** – `openAPI3Parser.processResponse` (`plugin/openapi/oas3_parser.go`) creates a response without `UniqueID` when the specification response has no content. The capture of an empty constant is skipped, so `lookupSpecResponse` finds no response ID and the OpenAPI response handler returns before the standard processor applies the status code. When a response has neither an example nor a schema, `generateExampleJSON` marshals an empty string, producing the body `""`.

## Goals / Non-Goals

**Goals:**

- Fix #144–#149 so that behaviour matches the updated specs.
- Keep the status, body and headers of security rejections unchanged (401, `Unauthorised`, `text/plain`), and keep routing them through each plugin's response hook as before.
- Keep the relative ranking of existing matches unchanged.

**Non-Goals:**

- Making resource-level security replace root-level security. `examples/rest/security` describes it that way, but the code has never done so; the specs now state that both apply, and the example's wording is corrected instead.
- Limiting root-level security to requests that the configuration would otherwise handle. A configuration's root `security` continues to apply to every request that reaches its plugin, as today.
- Making interceptors or resources that declare no criteria at all match every request.
- Validating `effect` and `default` values at start-up.

## Decisions

### Evaluate security in the pipeline instead of generating interceptors

Security sections stay on the configuration and on each resource after loading. `RunPipeline` evaluates them directly:

1. Root-level: before interceptors.
2. Resource-level: after the best-matching resource has been chosen, before rate limiting, passthrough, captures, steps and response.

Evaluation of a section (`internal/pipeline/security.go`):

- A condition is satisfied when every header, query and form criterion matches, using the same matcher as resources (`CalculateMatchScore` on a `RequestMatcher` built from the condition; a non-negative score means satisfied).
- If any satisfied condition has effect `Deny` (case-insensitive), the request is rejected.
- Otherwise, if any satisfied condition has effect `Permit` (or no effect), the request is permitted.
- Otherwise the request is rejected only if `default` is `Deny` (case-insensitive).

A rejection processes a synthetic 401 response through the plugin's `ProcessResponse` hook, as the deny interceptor did, and marks the response handled with a synthetic resource, so that the protected resource's `log` message is not emitted for a request it did not handle.

*Alternative considered:* keep the interceptor transformation and copy the resource's matching criteria onto the generated interceptors, switching `anyOf` to `allOf` and adding the deny conditions. Rejected because:

- an interceptor matching the resource's criteria is not the same as the resource being selected: a more specific resource without security, or a resource whose `allOf` expressions depend on values captured by user interceptors, would be misjudged;
- the matcher ignores `anyOf` when `allOf` is also set, so merging security expressions into a resource that uses `anyOf` would silently drop its criteria;
- a section without conditions would still need a way to match every request.

`transformSecurityConfig`, its generated interceptors, `buildSecurityEvalConditions` and the `resourceCounter` used for unique store keys are removed.

### Count path-only matches as matches

`RunPipeline` accepts a resource or interceptor when its score is positive, or when it is zero and the matcher declares at least one criterion (new `matcher.HasCriteria`). Scores are unchanged, so a `/{id}` resource (score 0) still ranks below `/abc` (score 1), and `/{id}` ranks above `/*` through the existing non-wildcard preference.

*Alternative considered:* give parameter and wildcard segments a score. This would change the ranking between existing resources (for example a literal path against a header criterion) and tie `/{id}` with `/abc`, so it was rejected.

`HasCriteria` covers method, path, headers, query, form and path parameters, the request body, `allOf`, `anyOf`, and the SOAP `operation`, `soapAction` and `binding` fields, so that SOAP resources distinguished only by those fields behave as before. The WebSocket plugin already adds one to the score for its `on` trigger.

### Run cleanup functions on every exit from response writing

`WriteToResponseWriter` defers the cleanup loop at its start, so cleanup runs after a normal write, after a hijacked connection and after a closed connection alike. Cleanup still runs after the response has been written, as before.

### Give content-less OpenAPI 3 responses an ID and an empty body

`openAPI3Parser.processResponse` creates the content-less response with a `UniqueID` and an empty `SparseResponse`, as the Swagger 2.0 parser does. `generateExampleRaw` returns an empty literal when there is neither an example nor a schema, so the body is empty rather than `""`. The interceptor's `Content-Type` header is already empty for such responses, so no content type is sent.

## Risks / Trade-offs

- [Resource-level security now runs after user interceptors] → An interceptor with `continue: false` that matches a protected resource's requests handles them without the resource's security being checked. This is consistent with interceptors ending a request before resources are processed; the spec records the evaluation order.
- [Root security now applies to all WebSocket event pipelines] → Previously the generated interceptors only ran for `message` events, because interceptors default to `on: message`. Root security is now checked for `open`, `message` and `close` events alike, using the upgrade request's headers. This is closer to the spec's "before any interceptors and resources".
- [Resources with only a parameter or wildcard path now match] → A configuration that relied on such a resource never matching, for example a catch-all `/*` added but never effective, will start serving it. This is the documented behaviour of the trailing wildcard and path parameter requirements.
- [Swagger 2.0 responses without a schema change slightly] → They previously returned the body `""` with the fallback `Content-Type: application/json`; they now return an empty body and no `Content-Type`, as required by the new "Responses without content" requirement.
- [`security_conditionN` store values disappear] → They were internal and undocumented; templates reading them are unlikely.
