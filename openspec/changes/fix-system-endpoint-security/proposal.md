# Proposal

## Why

Requests to `/system/status` and `/system/store` are dispatched before root security is evaluated. With `security.default: Deny`, an unauthenticated client can therefore read or change stored data, contrary to the documented behaviour that root security applies to every endpoint (#154).

## What Changes

- Evaluate root security before dispatching system endpoints, returning the existing 401 `Unauthorised` response when the request is not permitted.
- Preserve the request body while evaluating security so `formParams` conditions work and permitted store requests can still read it.
- Add regression coverage for missing and valid credentials on the status endpoint and store GET, POST and DELETE requests, including verification that rejected writes and deletes have no effect.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `security-conditions`: root security is evaluated before system endpoint dispatch as well as before interceptors and resources, with request-body matching preserved.

## Impact

- The shared HTTP request handler and security pipeline used by the HTTP server and AWS Lambda adapters.
- The `/system/status` and `/system/store` HTTP APIs when root security is configured.
- Integration tests for system endpoint security; no configuration format or dependency changes.
