# Proposal

## Why

Issue #163: every Redis store operation except whole-store deletion applies the configured `IMPOSTER_STORE_KEY_PREFIX`, so an instance deleting its store still scans `storeName:*` and wipes keys belonging to another instance sharing the same Redis database and store name under a different prefix. The earlier namespace-isolation work (change `2026-12-18-fix-redis-store-glob-injection`) stopped glob metacharacters from widening scans but left the configured key prefix out of the deletion namespace, so the reported cross-instance data loss remains.

## What Changes

- Whole-store deletion via the Redis backend is scoped to the namespace of the configured key prefix, consistent with how items are written, read and listed.
- When no key prefix is configured, whole-store deletion continues to remove all keys in the store, as today.
- Regression coverage for two configured key prefixes sharing one store name in one Redis database: deleting through one prefix leaves the other prefix's data intact.
- No changes to the HTTP API, endpoint paths or response formats.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `stores`: the Redis namespace for whole-store operations now includes the configured key prefix when one is set, so whole-store deletion affects only keys stored under that prefix.

## Impact

- Affected code: `internal/store/redis_store.go` and its tests.
- Affected API: `DELETE /system/store/NAME` with `IMPOSTER_STORE_KEY_PREFIX` set deletes fewer keys — only those in the prefixed namespace. This is the bug fix; requests, response codes and schema are unchanged.
- Affected systems: Redis databases shared by multiple Imposter instances using the same store names but different key prefixes.
- No new dependencies are required.
