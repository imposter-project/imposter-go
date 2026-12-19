# Design

## Context

See proposal.md - Why. The namespace-isolation helpers from change `2026-12-18-fix-redis-store-glob-injection` already exist in `internal/store/redis_store.go`: `escapeRedisGlob` (glob-escaping literal text) and `filterRedisKeysByNamespace` (per-key prefix verification). `DeleteStore` currently builds its namespace as `buildRedisKey(storeName, "")`, i.e. `storeName:`, which spans every configured key prefix. Every other Redis operation applies `applyKeyPrefix` to keys, so instance data is only ever readable or writable under `storeName:<prefix>.` when a prefix is set.

## Goals / Non-Goals

**Goals:**

- Make the `DeleteStore` namespace identical to the namespace used for writing and reading items, so an instance can only ever delete what it can write.
- Reuse the existing namespace helpers rather than introducing parallel ones.

**Non-Goals:**

- No change to `GetAllValues` or `DeleteValue` (they already apply the configured prefix via `applyKeyPrefix`).
- No change to the DynamoDB or in-memory backends.
- No new configuration for per-instance store ownership.

## Decisions

- Derive the namespace as `buildRedisKey(storeName, applyKeyPrefix(""))`, which yields `storeName:<prefix>.` when `IMPOSTER_STORE_KEY_PREFIX` is set and `storeName:` when it is unset. Alternative considered: a new `getStoreNamespace` helper — rejected in favour of reusing `applyKeyPrefix`, the single source of truth for how the prefix is applied to keys; this guarantees write and delete namespaces cannot drift apart again.
- Keep the existing scan-and-verify flow: escape the namespace with `escapeRedisGlob` for the SCAN pattern and keep `filterRedisKeysByNamespace` as the second guard before `DEL`. Alternative considered: relying on the pattern alone — rejected because a literal exact-prefix check per key is the defence the existing change established.
- Preserve unset-prefix behaviour exactly (delete all keys under `storeName:`) to avoid any breaking change for existing deployments that use no prefix.

## Risks / Trade-offs

- An operator relying on the buggy behaviour of deleting another prefix's keys through a prefixed instance loses that ability → that behaviour is the reported data-loss bug; release notes and the spec delta document the fix.
- A deployment that writes some keys without a prefix and later configures one cannot delete the unprefixed leftovers via whole-store deletion → they are already invisible to that instance for reads and listings, so this matches existing visibility behaviour; cleanup requires unsetting the prefix or manual `redis-cli` intervention.

## Migration Plan

No data migration. Roll back by reverting the commit; no persisted format changes.
