# Tasks

## 1. Regression coverage

- [x] 1.1 Add selector and pipeline tests for a configured resource beating a higher-scoring generated fallback, generated-only selection, and enforcement of the configured resource's `default: Deny`; run `go test ./internal/matcher/ ./internal/pipeline/` and confirm the new configured-priority cases reproduce the bypass before the fix
- [x] 1.2 Add OpenAPI and SOAP handler tests for configured `/{id}` and `/*` resources with `security.default: Deny`, asserting status 401, body `Unauthorised`, plain-text content type and no generated content; run `go test ./plugin/openapi/ ./plugin/soap/` and confirm the new cases reproduce the bypass before the fix

## 2. Configured-resource priority

- [x] 2.1 Update `matcher.FindBestMatch` to discard generated matches whenever a configured match exists, remove the obsolete equal-score generated-versus-configured branch, and preserve existing scoring within each group; verify with `go test ./internal/matcher/ ./internal/pipeline/ ./plugin/openapi/ ./plugin/soap/`
- [x] 2.2 Review the root README and documentation under `docs/` for generated-fallback priority statements, changing only documentation made inaccurate by this fix; verify the resulting diff is empty or limited to issue #155

## 3. Verification

- [x] 3.1 Run `make fmt`, `make test`, `npx openspec validate --all --strict`, `npx @lucinate-ai/concord check --json` and `npx @lucinate-ai/concord overlap --json`; verify all tests and checks pass and review the final diff for scope

## Workflow follow-up

- Create a draft pull request linked to issue #155 and check CI.
- After tests and CI pass, archive this change with spec sync, commit and push the archive, then mark the pull request ready and squash-merge it.
- Run strict OpenSpec validation against the archived result and record the merge commit.
