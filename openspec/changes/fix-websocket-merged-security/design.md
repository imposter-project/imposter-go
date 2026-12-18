# Design

## Context

`coalesceWebSocketConfigs` produces one `Config` containing resources from every WebSocket file. `pipeline.RunPipeline` evaluates that configuration's single root `Security` value before interceptors and resource matching, so the merged representation cannot retain a different root policy for each originating file. See `proposal.md` for the security impact.

## Goals / Non-Goals

**Goals:**

- Prevent unsafe merges before any plugin starts.
- Retain existing merging for configurations with no root policy or equal root policies.
- Cover separate files and multiple YAML documents in both load orders.

**Non-Goals:**

- Change security evaluation order or resource matching in the shared pipeline.
- Add per-resource root-policy ownership to the configuration model.
- Change merging for other plugin types or across separate calls to `LoadConfig`.

## Decisions

- Return an error from `coalesceWebSocketConfigs` when a later WebSocket configuration's root `Security` differs from the first one's, and propagate that error through `LoadConfig`. Returning no partial configuration prevents callers from accidentally starting with a partially merged result.
- Compare parsed `SecurityConfig` values with `reflect.DeepEqual`, including their conditions and matchers. Separately parsed but identical policies can therefore still merge, while absent and present policies remain distinct.
- Keep the first configuration's policy on the merged result only after every WebSocket configuration has been checked against it.

Per-resource policy ownership was considered but rejected for this fix: root security currently runs before resource selection, and interceptors and schedules also belong to the merged configuration. Preserving different policies would require a broader pipeline and connection design change. Rejecting every merge with any root policy was also considered, but would unnecessarily break configurations whose policies are identical.

## Risks / Trade-offs

- [Different policies that are semantically equivalent but not deeply equal are rejected] → This is fail-closed and affects startup only; users can consolidate the configuration.
- [Existing unsafe configurations no longer start] → Return a clear error naming the differing WebSocket root security policies so the configuration can be corrected.

## Migration Plan

No data migration is required. Users with different root policies across WebSocket files must consolidate them under one explicit root policy before upgrading. Rolling back would restore the unsafe merging behaviour, so rolling forward with corrected configuration is the preferred recovery path.
