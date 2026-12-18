# Proposal

## Why

The OIDC server currently accepts a stored bcrypt hash itself as the submitted password because it compares the configured and submitted values directly before attempting bcrypt verification. This lets anyone who obtains a configured hash sign in without knowing the original password (#160).

## What Changes

- Authenticate bcrypt-configured users only by verifying the submitted password against the stored hash.
- Reject a submitted value equal to the stored bcrypt hash unless it is also the original password.
- Retain plain-text password support, using a constant-time comparison.
- Add regression coverage for valid plaintext and bcrypt passwords, incorrect passwords, and submission of the stored bcrypt hash.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `oidc-server`: user login distinguishes bcrypt hashes from plaintext passwords and never accepts a stored bcrypt hash through direct comparison.

## Impact

- User authentication in `external/plugins/oidc-server/users.go` and its unit tests.
- The `oidc-server` user-login specification.
- No configuration format, endpoint, dependency or other plugin changes.
