# Tasks

## 1. Remove headers on null or undefined

- [x] 1.1 Add `RemoveHeader` to `ResponseState` in `internal/exchange/state.go` to delete the header and clear its canonical explicit flag (verify: `go test ./internal/exchange/ -run TestResponseState_RemoveHeader` passes)
- [x] 1.2 Change `withHeader` in `internal/steps/script/respond.go` to accept `goja.FunctionCall`, call `RemoveHeader` when the value is `null` or `undefined`, and otherwise set the header as before (verify: `go test ./internal/steps/script/ -run TestExecuteScriptStep` passes)

## 2. Regression tests

- [x] 2.1 Cover removal with `null`, with `undefined`, setting then removing, and removing a header that was never set, in `internal/steps/script/script_test.go` and `internal/exchange/exchange_test.go` (verify: the new cases pass, and each fails against the pre-fix `withHeader` signature)
- [x] 2.2 Cover that removal clears the explicit flag so a configured header of the same name applies as a fallback, through the response processing path in `internal/response/` (verify: the new test fails if `RemoveHeader` leaves the explicit flag set)

## 3. Verification

- [ ] 3.1 Run `make fmt` and `make test` with the full suite green (no formatting diffs)
- [ ] 3.2 Run `npx openspec validate --all --strict` with zero failures

## Workflow follow-up

- Archive the approved change with the `openspec-archive-change` skill before merging, then re-run `npx openspec validate --all --strict` and fix any failure before merging
