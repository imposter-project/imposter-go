# Spec Delta

## ADDED Requirements

### Requirement: SOAP request validation failures
When `validation.request` is `fail`, the SOAP plugin SHALL validate the first element in the SOAP Body against the operation's input schema and SHALL return HTTP 400 with a SOAP fault listing validation errors when the request is invalid.

#### Scenario: Invalid document literal request
- **WHEN** a document/literal request omits a required input element and `validation.request` is `fail`
- **THEN** the plugin returns status 400 and a SOAP fault containing the validation errors

#### Scenario: Invalid RPC literal request
- **WHEN** an RPC/literal request omits a required message part and `validation.request` is `fail`
- **THEN** the plugin returns status 400 and a SOAP fault containing the validation errors

### Requirement: SOAP RPC literal validation
When an RPC/literal operation has a resolvable input message, the plugin SHALL validate the operation-named wrapper and its message parts, including multiple parts and parts that reference declared elements.

#### Scenario: Valid composite RPC request
- **WHEN** an RPC/literal request supplies all declared parts in the operation wrapper
- **THEN** the request passes validation

#### Scenario: Incorrect RPC element part
- **WHEN** an RPC/literal request uses a part name instead of the referenced element name
- **THEN** the request fails validation

### Requirement: SOAP request validation logging
When `validation.request` is `log` and a request is invalid, the plugin SHALL log the validation errors and continue to serve the request using the configured response behaviour.

#### Scenario: Invalid request in log mode
- **WHEN** an invalid request is received with `validation.request` set to `log`
- **THEN** the errors are logged and the request is not rejected for validation

### Requirement: SOAP request validation default
When validation is not explicitly configured, the SOAP plugin SHALL use `IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR` and SHALL default to ignoring validation when that variable is unset.

#### Scenario: Validation disabled by default
- **WHEN** no validation behaviour is configured and the default environment variable is unset
- **THEN** an invalid request is served without an XSD validation fault

### Requirement: SOAP request validation fails open
When the input schema cannot be compiled or a request shape cannot be assessed, the plugin SHALL NOT reject the request solely because validation is unavailable or inconclusive.

#### Scenario: Unknown request wrapper
- **WHEN** the SOAP Body names an operation or element that is not declared by the WSDL
- **THEN** the request is not rejected by request validation

#### Scenario: Encoded RPC request
- **WHEN** an operation uses RPC/encoded rather than literal binding
- **THEN** its request is not assessed or rejected by XSD validation

### Requirement: Validation failure fault details
When request validation rejects an operation with a declared fault, the plugin SHALL return a SOAP fault containing the validation message and the declared fault detail. When no fault detail can be generated, the plugin SHALL return a generic SOAP fault.

#### Scenario: Declared fault in SOAP 1.1
- **WHEN** validation fails for a SOAP 1.1 request whose operation declares a fault
- **THEN** the response contains a SOAP 1.1 fault, a validation message and the declared detail element

#### Scenario: Declared fault in SOAP 1.2
- **WHEN** validation fails for a SOAP 1.2 request whose operation declares a fault
- **THEN** the response contains a SOAP 1.2 fault, a validation message and the declared detail element

#### Scenario: RPC fault detail
- **WHEN** validation fails for an RPC/literal operation with a declared fault
- **THEN** the fault detail uses the declared fault element without an operation response wrapper

#### Scenario: No declared fault
- **WHEN** validation fails for an operation without a declared fault
- **THEN** the response contains a generic SOAP fault without a detail element

## MODIFIED Requirements

### Requirement: SOAP faults
When a configured response sets `soapFault: true` or status 500, the plugin SHALL return a SOAP fault using the response's content or file, or one generated from the operation's fault message when neither is set. Generated faults SHALL include the declared fault detail when it can be generated, or a generic fault otherwise. The status SHALL be 500 when none is configured.

#### Scenario: Generated fault
- **WHEN** a resource sets `soapFault: true` without content and the operation defines a fault
- **THEN** the response status is 500
- **AND** the body contains a SOAP fault with an example of the operation's fault message as its detail
