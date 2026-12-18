# Design

## Context

See proposal.md for the motivation and the `security-conditions` delta for the required behaviour. `internal/handler/handler.go` currently dispatches `/system/status` and `/system/store` before reading the request body or calling any plugin. Root security is evaluated by `internal/pipeline`, so these requests never reach it. Reading a form body during security evaluation consumes `req.Body`, which the store handlers subsequently need.

## Goals / Non-Goals

**Goals:**

- Reuse the existing root security evaluation and 401 response rather than implementing a separate security check for system endpoints.
- Keep system endpoints ahead of configured interceptors, resources and passthrough after security permits the request.
- Preserve the exact request body for permitted system endpoint handlers.

**Non-Goals:**

- Changing resource-level security, CORS handling, system endpoint response formats or store semantics.
- Adding a new authentication mechanism or changing the configuration format.
- Changing the order in which normal resource requests are processed.

## Decisions

### Expose a shared root security entry point

Add an exported `pipeline.EnforceRootSecurity` wrapper around the existing `enforceSecurity` function. It will resolve the configuration's system XML namespaces, use the standard response processor when no protocol hook is supplied, and return whether the request was rejected. `RunPipeline` will use the same wrapper with its protocol response hook, keeping normal request behaviour unchanged.

The HTTP handler will call this wrapper for each loaded plugin configuration before dispatching a system endpoint. A rejection from any configuration stops dispatch and writes the existing response state to the client. Evaluating every loaded root section avoids selecting a plugin for a global endpoint and prevents a permissive configuration from bypassing a denying one.

*Alternative considered:* move system dispatch after the normal plugin loop. Rejected because a configured interceptor or resource could handle the request first, changing the existing precedence of system endpoints and potentially bypassing their fixed behaviour.

*Alternative considered:* duplicate the security condition logic in the HTTP handler. Rejected because the two implementations could diverge and the existing 401 response behaviour would be harder to preserve.

### Read and restore the body around system security

Move system dispatch below the existing `matcher.GetRequestBody` call and exchange construction. After all root security checks permit a system request, replace `req.Body` with a new reader over the saved bytes before calling the store or status handler. This is necessary because `ParseForm`, used by `formParams` conditions, consumes the body.

*Alternative considered:* read the body only when a security condition declares `formParams`. Rejected because it adds a second body-handling path and makes the handler responsible for inspecting security configuration details.

## Risks / Trade-offs

- [Form parsing consumes the request body] → Restore it from the saved bytes after security evaluation and cover a permitted form-authenticated store write with a regression test.
- [Multiple configurations can have different root security sections] → Evaluate each section in plugin order and reject on the first denial; add focused tests for the single-configuration behaviour required by this issue without changing normal multi-plugin routing.
- [System requests now have their bodies read before dispatch] → Use the existing body-read error path and keep the saved-body restoration limited to system requests.

## Migration Plan

No configuration or data migration is required. Deploy the updated binary and roll back to the previous binary if necessary. Configurations that relied on unauthenticated access to system endpoints will now need to satisfy their existing root security rules.
