# Design

## Context

See proposal.md for the motivation. `authenticateUser` in `external/plugins/oidc-server/users.go` currently compares the configured and submitted passwords directly, then calls `bcrypt.CompareHashAndPassword`. The direct comparison therefore authenticates a submitted copy of a stored bcrypt hash before bcrypt verification runs. The configuration has no separate field declaring whether a password is plaintext or hashed.

## Goals / Non-Goals

**Goals:**

- Use only bcrypt verification when the configured value is a valid bcrypt hash.
- Preserve plaintext password authentication with a constant-time comparison.
- Keep the change within the OIDC server's existing authentication path and tests.

**Non-Goals:**

- Adding a configuration field or changing the configuration format.
- Changing password hashing, login responses, sessions or token issuance.
- Changing authentication in other plugins.

## Decisions

### Classify the configured value before comparing passwords

Call `bcrypt.Cost` on the configured value. If it returns no error, the value is a valid bcrypt hash: call `bcrypt.CompareHashAndPassword` and return the user only when that verification succeeds. Do not perform a direct comparison in this branch, so submitting the stored hash cannot bypass verification.

If `bcrypt.Cost` returns an error, treat the configured value as plaintext and compare it with `subtle.ConstantTimeCompare`. This preserves support for arbitrary plaintext values, including strings that resemble malformed bcrypt hashes, while valid bcrypt hashes cannot fall back to direct comparison.

*Alternative considered:* attempt bcrypt verification first and fall back to direct comparison for every failed verification. Rejected because a submitted copy of the stored hash would still succeed through the fallback.

*Alternative considered:* detect hashes using only a `$2a$`, `$2b$` or `$2y$` prefix. Rejected because prefix checks do not establish that the complete value is a valid bcrypt hash and can misclassify plaintext values. `bcrypt.Cost` validates the encoded cost and hash structure using the existing dependency.

### Add focused regression tests

Extend the existing table-driven authentication tests in `users_test.go` with a case that submits Bob's complete stored bcrypt hash and expects no authenticated user. Retain cases proving that the original bcrypt password and a plaintext password still authenticate, and add an incorrect-password case for the bcrypt user. Generate a fresh bcrypt hash in a separate test rather than relying only on the fixed fixture, so the regression test also covers the current hash format produced by `hashPassword`. Add a `handleAuthorizePost` test in `auth_test.go` to verify the observable login behaviour: submitting the stored hash returns the invalid-credentials form, no redirect location and no authorisation code.

## Risks / Trade-offs

- [A valid bcrypt hash can no longer be used literally as a plaintext password] → This is the required security correction; users must submit the original password instead.
- [Malformed bcrypt-like values remain plaintext] → This preserves existing configuration compatibility; only values accepted by `bcrypt.Cost` receive bcrypt-only handling.
- [Constant-time comparison can still reveal password length through its running time] → This matches the standard library's comparison contract and avoids direct equality comparison; no new password-storage mechanism is introduced.

## Migration Plan

No configuration migration is required for users who know their original plaintext or bcrypt password. Anyone relying on the vulnerable behaviour must start using the original password. Roll back by reverting the release, noting that this restores the vulnerability.
