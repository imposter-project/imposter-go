# Tasks

## 1. Confined reference loading

- [ ] 1.1 Implement the on-demand confined filesystem with canonical root, absolute-path, lexical-escape and symbolic-link checks; verify allowed files open and absolute, traversing and escaping symbolic-link paths fail in unit tests.
- [ ] 1.2 Implement raw YAML/JSON `$ref` validation for downloaded root and nested local documents; verify fragment-only and HTTP(S) references remain unaffected while absolute and escaping local references fail in unit tests.

## 2. Downloaded-specification policy

- [ ] 2.1 Pass downloaded-source and configuration-root metadata into parser construction and require an explicit `IMPOSTER_OPENAPI_ALLOW_FILE_REFS=true` for downloads; verify local defaults are unchanged and unset, false, unrecognised and explicit-true download cases in parser tests.
- [ ] 2.2 Configure opted-in downloads to use the confined filesystem rooted at the configuration directory; verify a relative reference resolves and rejected references cannot expose file contents in parser tests.

## 3. Regression and integration verification

- [ ] 3.1 Add a Swagger 2 response-exfiltration regression test using a downloaded specification; verify the secret is absent by default and for absolute, traversing and symbolic-link escapes, and that an approved relative reference works only with explicit opt-in.
- [ ] 3.2 Run `make fmt`, targeted OpenAPI tests and `make test`; verify formatting is clean and all tests pass.
- [ ] 3.3 Run `npx openspec validate --all --strict` and `npx @lucinate-ai/concord check --json`; verify strict validation and concurrency checks pass without findings.

## Workflow follow-up

- Archive this change after the draft PR has green tests and CI, then rerun strict OpenSpec validation.
- Squash-merge the PR only after the archived change is committed and all checks are green.
