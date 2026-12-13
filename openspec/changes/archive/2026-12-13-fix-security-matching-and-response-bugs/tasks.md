# Tasks

## 1. Security evaluation in the pipeline (#144, #145, #146)

- [x] 1.1 Add security section evaluation (Deny conditions first, then any Permit condition, then `default`) to `internal/pipeline`, with unit tests covering one of several Permit conditions, Deny with each default, Deny over Permit, a condition without `effect`, and `default: Deny` without conditions; verify with `go test ./internal/pipeline/`
- [x] 1.2 Evaluate the root `security` section in `RunPipeline` before interceptors, and the selected resource's `security` section after best-match selection and before rate limiting, returning the 401 `Unauthorised` response through the plugin's response hook; verify with pipeline tests for a public and a protected resource in one configuration, and for a request that satisfies resource-level but not root-level security
- [x] 1.3 Remove the security-to-interceptor transformation from configuration loading and update `internal/config/security_test.go` so that loaded configurations keep their `security` sections; verify with `go test ./internal/config/`
- [x] 1.4 Add integration tests in `test/` for the reproduction configurations in #144, #145 and #146 and verify they pass with `go test ./test/`
- [x] 1.5 Correct `examples/rest/security` (README and comments), including its matcher syntax and its configuration file name so that it loads, to state that resource-level security applies in addition to root-level security and that any one `Permit` condition is sufficient, and verify the example's documented requests against a running server

## 2. Parameter-only and wildcard paths (#147)

- [x] 2.1 Add `HasCriteria` to `internal/matcher` and unit test it for each criterion type, including SOAP fields; verify with `go test ./internal/matcher/`
- [x] 2.2 Accept zero-score matches with declared criteria for resources and interceptors in `RunPipeline`, and add tests for `/{id}`, `/*`, a literal path preferred over `/{id}`, and an interceptor with a parameter-only path; verify with `go test ./internal/pipeline/ ./plugin/...`

## 3. Rate limit release on closed connections (#148)

- [x] 3.1 Run cleanup functions on every exit from `WriteToResponseWriter`, and add a test that they run when the connection is closed by `fail: CloseConnection`; verify with `go test ./internal/exchange/`
- [x] 3.2 Add an integration test with a concurrency threshold of 2 and `fail: CloseConnection`, checking that a third sequential request is not limited; verify with `go test ./test/`

## 4. OpenAPI responses without content (#149)

- [x] 4.1 Give content-less OpenAPI 3 responses a unique ID and return an empty body when a response has neither an example nor a schema, with tests for a 204-only OpenAPI 3 operation and a 202 Swagger 2.0 operation without a schema; verify with `go test ./plugin/openapi/`

## 5. Verification

- [x] 5.1 Run `make fmt`, `make test` and `npx openspec validate --all --strict`, and verify all pass

## Workflow follow-up

- Archive the change once the pull request has been reviewed, then run `npx openspec validate --all --strict`.
