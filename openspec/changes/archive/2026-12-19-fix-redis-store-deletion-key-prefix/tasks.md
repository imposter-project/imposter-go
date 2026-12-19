# Tasks

## 1. Scope Redis whole-store deletion to the configured key prefix

- [x] 1.1 In `internal/store/redis_store.go`, build the `DeleteStore` namespace as `buildRedisKey(storeName, applyKeyPrefix(""))` so it is `storeName:<prefix>.` when `IMPOSTER_STORE_KEY_PREFIX` is set and `storeName:` otherwise (verify: `go test -tags integration ./internal/store/ -run 'TestRedisStore_DeleteStoreKeyPrefixIsolation|TestRedisStore_StoreIsolation'` passes, covering both the prefixed and unprefixed cases)
- [x] 1.2 Continue to escape the namespace with `escapeRedisGlob` for the SCAN pattern and verify each key with `filterRedisKeysByNamespace` before `DEL` (verify: existing namespace-isolation integration tests remain green)

## 2. Regression tests

- [x] 2.1 Add an integration regression test for two configured key prefixes sharing one store in one Redis database: deleting the store through prefix `alpha` leaves `beta` keys intact and removes all `alpha` keys (verify: new test fails when the namespace omits the prefix and passes with the fix)
- [x] 2.2 Confirm whole-store deletion without a configured prefix still removes every key in the store without touching other stores, via the existing `TestRedisStore_StoreIsolation` or a focused sibling test (verify: that test is green)

## 3. Verification

- [x] 3.1 Run `make fmt` and `make test` with the full suite green (no lint or formatting diffs)
- [x] 3.2 Run `npx openspec validate --all --strict` with zero failures after the spec delta is in place

## Workflow follow-up

- Archive the approved change with the `openspec-archive-change` skill before merging, then re-run `npx openspec validate --all --strict` and fix any failure before merging
