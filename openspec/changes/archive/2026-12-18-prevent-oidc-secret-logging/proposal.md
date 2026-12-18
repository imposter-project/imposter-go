# Proposal

## Why

At TRACE level, the OIDC server plugin writes its complete raw configuration to the host logging pipeline. This exposes user passwords, client secrets, HMAC secrets and RSA private keys to anyone who can read the logs.

## What Changes

- Remove the raw OIDC configuration entry from TRACE logs.
- Retain non-sensitive configuration diagnostics containing only user and client counts.
- Add regression tests proving that configured passwords, client secrets, HMAC secrets and private keys never appear in plugin logs at TRACE level.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `oidc-server`: Add a configuration-logging requirement that prevents credentials and key material from appearing in logs while permitting non-sensitive configuration counts.

## Impact

- Affected code: OIDC server plugin configuration logging and its tests.
- No configuration format, API, dependency or endpoint behaviour changes.
- Log readers will no longer receive raw OIDC configuration values at TRACE level.
