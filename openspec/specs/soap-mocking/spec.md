# soap-mocking Specification

## Purpose

Defines how Imposter serves mock SOAP responses from WSDL documents.

## Requirements

### Requirement: Supported versions

The `soap` plugin SHALL accept WSDL 1.1 and WSDL 2.0 documents given by `wsdlFile`, and requests using SOAP 1.1 or SOAP 1.2 envelopes.

#### Scenario: SOAP 1.2 request

- **WHEN** a client sends a SOAP 1.2 envelope for an operation in the WSDL
- **THEN** the response content type is `application/soap+xml`

#### Scenario: SOAP 1.1 request

- **WHEN** a client sends a SOAP 1.1 envelope for an operation in the WSDL
- **THEN** the response content type is `text/xml`

### Requirement: POST requests only

The plugin SHALL handle only `POST` requests.

#### Scenario: GET request

- **WHEN** a client sends a `GET` request and no other configuration handles it
- **THEN** the response status is 404

### Requirement: Operation selection by SOAPAction

When the request has a `SOAPAction` header, or an `action` parameter in a SOAP 1.2 `Content-Type`, the plugin SHALL select the operation with that action. It SHALL NOT handle the request when no operation has that action.

#### Scenario: Unknown action

- **WHEN** the `SOAPAction` header matches no operation
- **THEN** the plugin does not handle the request

### Requirement: Operation selection by body

When the request has no action, the plugin SHALL select the operation by the first element in the SOAP body. It SHALL NOT handle the request unless exactly one operation matches.

#### Scenario: Document-style request

- **WHEN** the body's first element is the input element of one operation
- **THEN** that operation is selected

#### Scenario: RPC-style request

- **WHEN** the body's first element has the name of an RPC-style operation
- **THEN** that operation is selected

### Requirement: SOAP matching criteria

Resources and interceptors SHALL be able to match on `operation`, `soapAction` and `binding`, together with the general request criteria.

#### Scenario: Operation match

- **WHEN** a resource sets `operation: getPetById` and the request is for that operation
- **THEN** the resource matches

### Requirement: Generated responses

When an operation's output can be generated from the WSDL's schema and no configured response replaces it, the plugin SHALL return status 200 with an example output message in a SOAP envelope that uses the request's envelope namespace.

#### Scenario: No resource configured

- **WHEN** a configuration contains only `wsdlFile` and a client calls an operation
- **THEN** the response contains an example of the operation's output message

### Requirement: SOAP faults

When a configured response sets `soapFault: true` or status 500, the plugin SHALL return a fault using the response's content or file, or one generated from the operation's fault message when neither is set. The status SHALL be 500 when none is configured.

#### Scenario: Generated fault

- **WHEN** a resource sets `soapFault: true` without content and the operation defines a fault
- **THEN** the response status is 500
- **AND** the body contains an example of the fault message

### Requirement: Invalid envelopes

The plugin SHALL return a SOAP fault with status 400 when the body of a `POST` request is not a recognised SOAP envelope with a body element.

#### Scenario: Body is not XML

- **WHEN** a client sends a `POST` request with a plain-text body
- **THEN** the response status is 400
- **AND** the body is a SOAP fault

### Requirement: Step failures

When a step fails, the plugin SHALL return a SOAP fault with status 500.

#### Scenario: Script error

- **WHEN** a script step throws an exception
- **THEN** the response is a SOAP fault with status 500
