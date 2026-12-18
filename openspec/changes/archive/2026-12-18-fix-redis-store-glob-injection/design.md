# Design

## Context

`RedisStoreProvider.GetAllValues` and `DeleteStore` currently pass store names and key prefixes directly into Redis `SCAN MATCH` patterns. Redis interprets `*`, `?`, character classes and backslashes in those patterns. See `proposal.md` for the security impact and `specs/stores/spec.md` for the required behaviour.

## Goals / Non-Goals

**Goals:**

- Construct scan patterns in which every literal namespace component is escaped and only the intended trailing wildcard remains active.
- Apply the same literal-namespace check to every key returned by a scan before any read or deletion.
- Test the escaping and namespace filtering without external services, and exercise the actual Redis behaviour with the existing integration suite.

**Non-Goals:**

- Changing key encoding, endpoint routes, request parameters or response bodies.
- Rejecting store names or key prefixes that contain glob metacharacters.
- Changing deletion semantics for individual keys or other storage backends.

## Decisions

### Escape literal text and append one wildcard

Build the complete literal namespace first. For listings this is the store name, colon, configured key prefix and requested key prefix; for whole-store deletion it is the store name and colon. Escape backslashes and Redis glob metacharacters in that literal value, then append `*` for the scan.

This preserves existing valid names containing metacharacters. Rejecting those names would be a breaking change, while hashing or encoding keys would require data migration. Escaping alone is insufficient because the requirements also call for checking scan results.

### Filter every scan result by literal prefix

Use a shared helper to retain only keys beginning with the exact literal namespace. `GetAllValues` must filter before `GET`, and `DeleteStore` must filter before `DEL`. A plain prefix check distinguishes the intended namespace from similarly named stores and prefixes and provides defence in depth if a scan returns an unexpected key.

The helper also gives the filtering rule a focused unit test without requiring a Redis container.

### Cover both unit and integration behaviour

Add unit tests for all escaped characters and for acceptance or rejection of scanned keys. Extend the existing Redis integration tests with wildcard and character-class store names, requested key prefixes and configured key prefixes, including neighbouring keys that the old patterns would incorrectly match.

## Risks / Trade-offs

- [Incorrect escaping could either widen a pattern or prevent literal keys from matching] → Cover each metacharacter in unit tests and verify representative patterns against a real Redis server.
- [Filtering adds a prefix check for each scanned key] → Limit checks to the existing scan batches; no additional Redis round trips are introduced.
- [Existing keys containing metacharacters may previously have been listed through broader patterns] → Literal escaping preserves direct access to those keys while intentionally removing cross-namespace matches.

## Migration Plan

No data or configuration migration is required. Deploy the updated binary normally; rollback restores the previous binary but also restores the vulnerable scan behaviour.
