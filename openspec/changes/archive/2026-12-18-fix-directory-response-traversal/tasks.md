# Tasks

## 1. Path validation and regression tests

- [x] 1.1 Update `utils.ValidatePath` to use `filepath.Rel` containment and add nested-base unit cases; verify with `go test ./pkg/utils`.
- [x] 1.2 Validate directory response request paths against the configured response directory and add an encoded-parent-segment sibling-file regression test; verify with `go test ./internal/response`.

## 2. Integration checks

- [x] 2.1 Run `make fmt` and confirm the working tree contains only the intended formatted changes.
- [x] 2.2 Run `make test` and `npx openspec validate --all --strict`; confirm all tests and specification checks pass.

## Workflow follow-up

- Archive this change after implementation and CI are green, then rerun strict specification validation.
