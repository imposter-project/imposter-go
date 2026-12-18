# Tasks

## 1. Shared root security entry point

- [x] 1.1 Add `pipeline.EnforceRootSecurity`, using the standard response processor when no protocol hook is supplied, and refactor `RunPipeline` to call it; verify existing root and resource security tests pass with `go test ./internal/pipeline/`

## 2. System endpoint enforcement

- [x] 2.1 Move system endpoint dispatch after request-body reading and exchange construction, evaluate every loaded root security section before dispatch, write a rejection without calling the endpoint, and restore the saved body before permitted dispatch; verify the handler and pipeline packages compile with `go test ./internal/handler/ ./internal/pipeline/`
- [x] 2.2 Add integration regression tests for missing and valid credentials on `/system/status` and store GET, POST and DELETE requests, checking 401 `Unauthorised` responses and that rejected POST and DELETE requests leave stored data unchanged; verify with `go test ./test/ -run TestSecurity_SystemEndpoints`

## 3. Request body preservation

- [x] 3.1 Add a regression test where a root `formParams` condition permits a store write and the endpoint receives the same body after form parsing; verify with `go test ./test/ -run TestSecurity_SystemEndpointFormParams`

## 4. Verification

- [x] 4.1 Run `make fmt`, `make test` and `npx openspec validate --all --strict`, and verify all pass

## Workflow follow-up

- Create a draft pull request linked to #154 and check CI; fix and rerun any failures.
- Archive this change after local tests and CI are green, then run `npx openspec validate --all --strict` against the archived specs.
- Squash-merge the pull request only after the archived change and all CI checks are green.
