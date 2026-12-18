# Tasks

## 1. OIDC password verification

- [x] 1.1 Add regression tests in `external/plugins/oidc-server/users_test.go` for rejection of fixed and newly generated stored bcrypt hashes, rejection of an incorrect bcrypt password, and continued acceptance of original bcrypt and plaintext passwords; add a login-handler test in `auth_test.go` proving that a stored hash returns the login error and issues no authorisation code; run the focused tests against the current implementation and verify that the stored-hash cases reproduce #160
- [x] 1.2 Update `authenticateUser` in `external/plugins/oidc-server/users.go` to classify valid bcrypt hashes with `bcrypt.Cost`, use only `bcrypt.CompareHashAndPassword` for them, and use `subtle.ConstantTimeCompare` for plaintext values; verify with `go test ./external/plugins/oidc-server/`

## 2. Verification

- [x] 2.1 Run `make fmt`, `make test` and `npx openspec validate --all --strict`, and verify that all pass

## Workflow follow-up

- Create a draft pull request linked to #160 and check CI.
- After local tests and CI pass, archive the change with spec synchronisation and run `npx openspec validate --all --strict` again.
- Mark the pull request ready and squash-merge only with green tests and CI.
