# Proposal

## Why

SOAP mocks currently serve requests without checking them against the WSDL, and generated fault responses do not consistently use the operation's declared fault message. This addresses imposter-project/imposter#718. Adding opt-in XSD validation will let users reject invalid document/literal and RPC/literal requests while preserving the existing mock behaviour when validation is not enabled.

## What Changes

- Add the existing `validation.request` configuration to the SOAP plugin, with `fail`, `log` and `ignore` behaviour and a fail-soft default when a request cannot be assessed.
- Validate document/literal requests and synthesise operation wrappers for RPC/literal requests, including composite and element-based message parts; skip encoded or ambiguous shapes rather than falsely rejecting them.
- Reuse WSDL-declared fault generation for validation failures and generated SOAP faults, with SOAP 1.1/1.2 detail elements, no RPC response wrapper in fault details, and a generic fault fallback when generation is unavailable.
- Preserve configured fault content, files, status, delay and failure behaviour; correct the configuration-schema condition for `specFile`, add a strictly validated SOAP example and documentation, and align existing SOAP example schemas with their documented qualified requests.
- Use a pure-Go XSD validator so validation adds no cgo or system-library dependency. No intentional breaking change is made for configurations that do not enable request validation.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `soap-mocking`: add request-validation behaviour and clarify generated SOAP fault envelopes and declared fault details.
- `configuration-loading`: ensure startup validation accepts configurations for plugins that do not use `specFile`.

## Impact

Affects the SOAP plugin's request pipeline, WSDL example generation, configuration documentation and schema validation. Adds the pure-Go `github.com/knroy/go-xml/v2` dependency and SOAP validation examples/tests. Existing REST, OpenAPI, websocket and other plugin behaviour is unchanged.
