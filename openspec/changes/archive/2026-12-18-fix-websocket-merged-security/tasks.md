# Tasks

## 1. Guard WebSocket configuration merging

- [x] 1.1 Make `coalesceWebSocketConfigs` compare root security policies and return an error for differing policies, propagate the error through `LoadConfig`, and update existing callers; verify with `go test ./internal/config -run 'TestCoalesceWebSocketConfigs|TestMergeSystem'`.

## 2. Add merge regression tests

- [x] 2.1 Add unit tests proving differing root policies are rejected in both orders and identical policies still merge; verify with `go test ./internal/config -run TestCoalesceWebSocketConfigs`.
- [x] 2.2 Add `LoadConfig` tests for separate files and multiple YAML documents with public and private configurations in both orders; verify with `go test ./internal/config -run TestLoadConfig_WebSocketRootSecurity`.

## 3. Verify the complete change

- [x] 3.1 Run `make fmt`, `make test` and `npx openspec validate --all --strict`; verify all three commands pass.

## Workflow follow-up

- Archive the change and sync its delta spec after implementation, the draft PR and CI are green.
- Run strict OpenSpec validation again after archiving and before merging.
