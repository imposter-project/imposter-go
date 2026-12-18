# Tasks

## 1. Prevent sensitive configuration logging

- [x] 1.1 Add TRACE-level regression tests through `OIDCServer.Configure` for HMAC and RSA configurations, asserting that passwords, client secrets, signing secrets, private keys and base64-encoded raw configuration are absent; run the tests against the current code and confirm they expose the leak.
- [x] 1.2 Remove the raw configuration TRACE entry while retaining user and client counts, then run the OIDC server package tests and confirm the regression tests and existing tests pass.

## 2. Verify the complete change

- [x] 2.1 Run `make fmt`, `make test` and `npx openspec validate --all --strict`, review the final diff and confirm all checks pass without unrelated changes.

## Workflow follow-up

- Create a draft PR linked to issue #158 and resolve any test or CI failures.
- After tests and CI are green, archive this change with its delta spec synced, run strict validation again, and squash-merge the PR.
