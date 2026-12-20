# Proposal

## Why

Issue #110: in the JVM engine, passing `null` to `withHeader()` removes the header, but the Go engine coerced `null` to an empty string and emitted a blank header instead. Scripts that clear a header this way therefore produce different responses in the Go engine.

## What Changes

- `withHeader(name, null)` and `withHeader(name, undefined)` in a script remove the named header instead of setting it to an empty string.
- Removing a header also clears its explicitly-set marker, so a header of the same name in the resource's response configuration can apply as a fallback.
- Removing a header that was never set is a no-op.
- Regression coverage for null and undefined removal, for setting then removing a header, and for removing a header that does not exist.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `steps-and-scripting`: `withHeader` with a `null` or `undefined` value removes the header, matching the JVM engine, rather than setting an empty value.

## Impact

- Affected code: `internal/steps/script/respond.go`, `internal/exchange/state.go`, and their tests.
- Affected behaviour: scripted responses that pass `null` or `undefined` to `withHeader` no longer emit a blank header; the header is absent unless the resource's response configuration supplies one as a fallback. Other `withHeader` calls are unchanged.
- No new dependencies are required.
