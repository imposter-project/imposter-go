# Design

## Context

See proposal.md - Why. `withHeader` in `internal/steps/script/respond.go` was declared as `withHeader(name, value string)`, so goja coerced a JavaScript `null` to `""` before the function body ran, and the empty string was stored as the header value. Response header precedence is tracked in `internal/exchange/state.go`: `SetHeader` marks a header explicit, and `internal/response/response.go` skips configured headers whose name is marked explicit, so configuration acts as a fallback only for headers a script has not set.

## Goals / Non-Goals

**Goals:**

- Detect `null` and `undefined` values before they are coerced to strings, and remove the header in those cases.
- Clear the explicit marker on removal so a configured header of the same name can apply as a fallback, matching the precedence established for script-set headers.
- Preserve existing behaviour for all other values, including numbers and booleans, which continue to be stringified.

**Non-Goals:**

- No change to other `respond()` methods, or to how configured headers are otherwise applied.
- No change to header handling outside script steps.

## Decisions

- Change `withHeader` to take `goja.FunctionCall` and inspect `call.Argument(1)` with `goja.IsNull` and `goja.IsUndefined`. Alternative considered: keep the `string` signature and treat an empty string as removal — rejected because an explicit empty value is a legitimate header value, and the coercion already destroys the distinction between `null` and `""`.
- Add `RemoveHeader` to `ResponseState`, deleting the header from the headers map and clearing its canonical explicit flag. Alternative considered: only deleting from the map — rejected because a stale explicit flag would block the configured fallback that removal is meant to allow. The map deletion also matches header names canonically, since `SetHeader` stores the name as given: deleting only the exact string would leave a header set under a different casing behind.
- Guard the explicit-flag deletion on a nil map, mirroring the existing nil handling in `SetHeader` and `ClearExplicitFlags`.

## Risks / Trade-offs

- A script passing `null` previously emitted a blank header; it now emits no header (or the configured fallback) → that is the reported bug, and it matches the JVM engine.
- Calling `withHeader` with no value argument passes `undefined` and therefore removes the header → consistent with treating an omitted value as `undefined` in JavaScript.

## Migration Plan

No data migration. Roll back by reverting the commit; no persisted format changes.
