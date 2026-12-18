# Proposal

## Why

Redis store listings and deletions interpret store names and key prefixes as glob patterns. A request containing wildcard or character-class metacharacters can therefore read or delete keys belonging to other stores, other key prefixes or other applications sharing the Redis database.

## What Changes

- Treat Redis store names, configured key prefixes and requested key prefixes as literal text when listing or deleting items.
- Restrict every Redis scan to the intended literal store and key-prefix namespace, and check each returned key against that namespace before reading or deleting it.
- Add regression coverage for wildcards, character classes and other Redis glob metacharacters across stores and configured key prefixes.
- Preserve the existing HTTP API, response formats and literal key behaviour.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stores`: Redis-backed store listing and deletion must remain within the exact literal namespace requested, including when names or prefixes contain Redis glob metacharacters.

## Impact

- Affected code: `internal/store/redis_store.go` and its tests.
- Affected API: `GET /system/store/NAME` and `DELETE /system/store/NAME` become safe for names and prefixes containing glob metacharacters; no endpoint or response schema changes.
- Affected systems: Redis databases shared by multiple stores or applications.
- No new dependencies are required.
