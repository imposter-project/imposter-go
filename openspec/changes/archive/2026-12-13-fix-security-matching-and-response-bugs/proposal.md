# Proposal

## Why

Six known bugs (#144–#149) make Imposter behave differently from its configuration: security rules protect the wrong requests or none at all, some resources can never match, rate limit counts leak, and OpenAPI operations without response content return the wrong status. The OpenSpec baseline deliberately left these behaviours out of the specs, so the fixes need to add the intended behaviour to them.

## What Changes

- Apply a resource's `security` block only to requests handled by that resource, instead of to every request handled by the configuration (#144).
- Permit a request when it satisfies any one of a `security` block's `Permit` conditions, instead of requiring all of them (#145).
- Enforce `Deny` rules: a satisfied condition with `effect: Deny` rejects the request, whatever the default, and `default: Deny` with no conditions rejects every request (#146).
- Match resources and interceptors whose path consists only of path parameters or a trailing wildcard when no other criteria are declared (#147).
- Release the rate limit count of a request whose response closes the connection with `fail: CloseConnection` (#148).
- Return the declared status code, with an empty body, for OpenAPI 3 operations whose default response has no content, such as a 204 (#149).
- The internal `security_condition…` values that security rules wrote to the request store are no longer written. They were never documented.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `security-conditions`: `Permit` conditions are alternatives; `Deny` conditions and `default: Deny` without conditions are enforced; resource-level security is scoped to the resource and evaluated once that resource has been selected.
- `request-matching`: paths made only of parameters or a trailing wildcard match without other criteria, and rank below literal paths.
- `rate-limiting`: a request whose connection is closed by a simulated failure stops being counted as active.
- `openapi-mocking`: the default response status is chosen, and returned, for responses without content as well as with content.

## Impact

- Security evaluation moves from configuration loading, where it generated interceptors, into the shared request pipeline used by the REST, OpenAPI, SOAP, WebSocket and external plugins.
- Request matching in the shared pipeline, which affects resources and interceptors of every plugin that uses it.
- Response writing in the HTTP server adapter.
- The OpenAPI 3 parser and example generation for responses without content.
- `examples/rest/security`, whose README and configuration describe resource-level security as overriding root-level security.
