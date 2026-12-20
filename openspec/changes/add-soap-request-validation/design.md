# Design

## Context

The SOAP plugin already has WSDL parsing, schema extraction and example generation, while the shared configuration already defines request-validation behaviours for OpenAPI. The implementation must remain optional and pure Go, and must not turn an incomplete schema assessment into a rejected request. See `proposal.md` for motivation and the delta specifications for the observable contract.

## Goals / Non-Goals

**Goals:**

- Compile the WSDL schemas once at startup and validate assessable SOAP request bodies without cgo.
- Support document/literal and RPC/literal requests, including composite and element-based parts.
- Reuse one fault-construction path for validation failures and generated SOAP faults.
- Preserve configured fault content, files, status, delay and failure behaviour.

**Non-Goals:**

- Response validation or WS-SecurityPolicy enforcement. In particular, the issue's `sp:EndorsingSupportingTokens` example requires a `<Header>` through policy rather than the message XSD; use request matchers such as XPath/body matching, or script steps, for those checks instead.
- XSD validation of RPC/encoded requests or ambiguous message shapes.
- Changes to unrelated plugin behaviour or unrelated WSDL migrations.

## Decisions

### Schema compilation and loading

Use `github.com/knroy/go-xml/v2` because it provides pure-Go XSD validation without a libxml2/cgo dependency. Exclude the base XSD namespace (`http://www.w3.org/2001/XMLSchema`), which the validator already provides and which otherwise causes built-in type redefinition errors. Stage and deduplicate extracted schemas by file name before loading them. If loading fails, retry with only the known extraction artefacts removed: stray `name` attributes on `xs:schema` and imports or includes that reference the schema's own namespace. Compilation failure disables validation rather than preventing the server from starting.

Alternatives considered were cgo/libxml2, which would complicate static and Lambda builds, and extending the in-house schema generator, which is not a general validator.

### Request assessment

Validate only when the assembled schema declares the Body's first element as a global element. This naturally covers document/literal requests and avoids rejecting unknown shapes. For RPC/literal operations, compile a per-operation wrapper schema: type parts become inline child declarations and element parts become references. Skip encoded operations and operations whose parts cannot be resolved unambiguously. Validation errors are returned only for a completed XSD assessment; parser, resource-limit and other unexpected errors fail open.

### Configuration and responses

Reuse the existing validation configuration and `IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR`; an unset default remains `ignore`. `fail` returns HTTP 400 with a SOAP fault, while `log` records the errors and continues through the normal response pipeline.

Use a shared SOAP fault builder for generic and operation-aware faults. A message is plain text and is escaped exactly once; generated detail remains XML. SOAP 1.1 uses `detail`, and SOAP 1.2 uses the envelope-namespace `Detail` element. Fault generation is role-aware so an RPC operation's fault detail uses its declared fault element directly, never an operation `Response` wrapper. If detail generation fails, discard partial output and use a generic fault. Configured content and file responses bypass generated fault construction and retain their existing status, delay and failure settings.

Correct the configuration schema so `specFile` is required only for the OpenAPI plugin, rather than imposing it on every plugin.

## Risks / Trade-offs

- **Strict XSD form rules can reject documented requests.** WSDLs with unqualified local elements may receive qualified children. Document the `elementFormDefault` caveat, provide a strictly qualified example, and align existing SOAP example schemas with their documented qualified requests so validation accepts those examples.
- **WSDL parser extraction can produce duplicate or non-conforming schemas.** Deduplication, conservative cleaning and fail-open loading limit false rejections without hiding all schema errors.
- **RPC wrappers are not declared in the source WSDL.** Per-operation schemas make literal RPC assessable, while encoded and ambiguous operations remain explicitly skipped.
- **Fault example generation can fail.** Log the error and return a generic SOAP fault so validation or response handling cannot stop the mock serving.
- **Text and XML detail have different escaping requirements.** Escape fault messages once in the shared builder and leave schema-generated detail XML intact.

## Migration Plan

No configuration migration is required. Validation remains disabled by default, so existing mocks keep their behaviour until users opt in. Rollback is to disable `validation.request` or remove the SOAP validation configuration; no stored data is migrated.
