# security-conditions Specification

## Purpose

Defines how a configuration can reject requests that do not carry the expected headers, query parameters or form parameters.

## Requirements

### Requirement: Deny by default

When the root `security` section sets `default: Deny` and has a condition with effect `Permit`, the engine SHALL return status 401 with the plain-text body `Unauthorised` to requests that do not satisfy the condition.

#### Scenario: Credentials missing

- **WHEN** the condition requires the header `Authorization: Bearer token123` and the request does not have it
- **THEN** the response status is 401

#### Scenario: Credentials present

- **WHEN** the request contains the required header
- **THEN** the request is processed as normal

### Requirement: Condition criteria

A security condition SHALL be able to check `requestHeaders`, `queryParams` and `formParams`, using plain values or the match operators supported by resources. All checks in a condition SHALL pass for it to be satisfied.

#### Scenario: One of two checks fails

- **WHEN** a condition requires a header and a query parameter, and the request has only the header
- **THEN** the condition is not satisfied

### Requirement: Evaluation order

The engine SHALL evaluate security conditions before any configured interceptors and resources.

#### Scenario: Rejected request

- **WHEN** a request is rejected with status 401
- **THEN** configured interceptors and resources are not processed

### Requirement: Permit by default

When `security` does not set `default: Deny`, the engine SHALL NOT reject requests because of security conditions.

#### Scenario: No default set

- **WHEN** the `security` section omits `default`
- **THEN** requests are processed as normal
