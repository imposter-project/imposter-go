# Tasks

## 1. Schema loading and request validation

- [x] 1.1 Add the pure-Go XSD dependency and implement staged, deduplicated schema loading with conservative cleaning and fail-soft compilation; verify `go mod tidy` is clean and the SOAP schema-loading tests pass.
- [x] 1.2 Implement document/literal request assessment and validation-error formatting; verify valid, missing, bad-datatype, unexpected, malformed, unqualified-form and uncompilable-schema tests pass.
- [x] 1.3 Implement RPC/literal wrapper validation for type, composite and element parts, while skipping encoded and ambiguous operations; verify the RPC wrapper and request tests pass.

## 2. Handler and SOAP fault generation

- [x] 2.1 Wire `fail`, `log` and default validation behaviour into the SOAP request pipeline; verify handler tests cover HTTP 400, continued serving, logging and disabled validation.
- [x] 2.2 Add shared generic and operation-aware SOAP fault construction with single text escaping, SOAP 1.1/1.2 detail elements, role-aware RPC fault details and generic fallback; verify the SOAP fault and RPC fault tests pass.
- [x] 2.3 Preserve configured fault content, file, status, delay and failure settings; verify the configured-response tests pass.

## 3. Configuration, examples and documentation

- [x] 3.1 Correct the configuration-schema condition so `specFile` is required only for OpenAPI; verify configuration-schema tests cover REST and OpenAPI configurations.
- [x] 3.2 Add the strictly qualified SOAP validation example, align existing SOAP example schemas with their documented qualified requests, and document configuration, behaviour and the `elementFormDefault` caveat; verify the example validation script, example-readiness tests and documentation checks pass.
- [x] 3.3 Document the issue #718 WS-SecurityPolicy missing-`<Header>` limitation and the request-matcher/script workarounds; verify the SOAP validation documentation includes that context.

## 4. Integration verification

- [x] 4.1 Run formatting, the build and the complete Go test suite; verify `make fmt`, `make build`, `make test` and `go test ./...` complete successfully.
- [x] 4.2 Exercise valid and invalid document/literal and RPC/literal requests through the handler; verify the integration tests confirm the expected response statuses and SOAP fault details.

## Workflow follow-up

- Apply the approved change and archive it before merging so the main specifications are updated.
- Run `npm ci` and `npx openspec validate --all --strict` after archiving, and fix any validation failure before merging.
