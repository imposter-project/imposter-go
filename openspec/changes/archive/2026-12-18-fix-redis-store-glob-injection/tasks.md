# Tasks

## 1. Literal pattern and namespace helpers

- [x] 1.1 Add Redis glob escaping and literal-namespace filtering helpers, with unit tests for every metacharacter and unexpected scan keys; verify with `go test ./internal/store -run 'TestEscapeRedisGlob|TestFilterRedisKeysByNamespace'`.

## 2. Namespace-safe Redis operations

- [x] 2.1 Update Redis listing and whole-store deletion to scan with escaped literal namespaces and filter every returned key before reading or deleting; verify with `go test ./internal/store`.
- [x] 2.2 Add Redis integration regressions for wildcard and character-class store names, requested key prefixes and configured key prefixes; verify with `go test -tags integration ./internal/store -run TestRedisStore_GlobMetacharactersAreLiteral`.

## 3. Full verification

- [x] 3.1 Run `make fmt`, `make test`, the complete Redis integration suite and `npx openspec validate --all --strict`; verify that all commands pass.

## Workflow follow-up

- Create a draft pull request linked to issue #156 and check CI.
- Archive this change after implementation and CI are green, then run strict validation against the archived specs.
- Squash-merge the pull request only after all tests and CI checks pass.
