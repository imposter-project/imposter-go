# Proposal

## Why

Generated OpenAPI and SOAP fallback resources can outrank a matching configured resource, so the configured resource's security policy is never evaluated. This allows a generated response to bypass `default: Deny`, including for broad `/{id}` and `/*` resources (#155).

## What Changes

- Select among configured resource matches before considering resources generated from OpenAPI or WSDL specifications, regardless of their match scores.
- Use a generated fallback resource only when no configured resource matches.
- Preserve best-match scoring and wildcard preference between configured resources, and between generated resources when no configured resource matches.
- Add regression coverage for OpenAPI and SOAP requests matching configured `/{id}` and `/*` resources with `security.default: Deny`, verifying a 401 `Unauthorised` response instead of generated content.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `request-matching`: configured resources take precedence over specification-generated fallback resources whenever both match; scoring still chooses between resources within each group.
- `security-conditions`: resource-level security is enforced when a configured resource matches alongside a higher-scoring generated fallback.

## Impact

- Shared resource selection in the request pipeline, affecting plugins that use specification-generated fallback resources.
- OpenAPI and SOAP request handling and their regression tests.
- No configuration format, API or dependency changes.
