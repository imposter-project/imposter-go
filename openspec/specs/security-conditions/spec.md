# security-conditions Specification

## Purpose

Defines how a configuration can reject requests that do not carry the expected headers, query parameters or form parameters.

## Requirements

### Requirement: Deny by default

When a `security` section sets `default: Deny`, the engine SHALL return status 401 with the plain-text body `Unauthorised` to requests that satisfy none of its conditions with effect `Permit`. A section with no `Permit` conditions SHALL reject every request it applies to.

#### Scenario: Credentials missing

- **WHEN** the condition requires the header `Authorization: Bearer token123` and the request does not have it
- **THEN** the response status is 401

#### Scenario: Credentials present

- **WHEN** the request contains the required header
- **THEN** the request is processed as normal

#### Scenario: One of several Permit conditions satisfied

- **WHEN** one `Permit` condition requires the header `X-A: 1`, another requires the header `X-B: 1`, and the request has only `X-B: 1`
- **THEN** the request is processed as normal

#### Scenario: No conditions

- **WHEN** the `security` section sets `default: Deny` and has no conditions
- **THEN** the response status is 401

### Requirement: Deny conditions

The engine SHALL return status 401 with the plain-text body `Unauthorised` to a request that satisfies a condition with effect `Deny`, whatever the section's `default` and even when the request also satisfies a `Permit` condition. A condition that does not set `effect` SHALL be treated as `Permit`.

#### Scenario: Deny condition with default Permit

- **WHEN** `default` is `Permit`, a `Deny` condition requires the header `X-Bad: 1`, and the request has that header
- **THEN** the response status is 401

#### Scenario: Deny condition with default Deny

- **WHEN** `default` is `Deny`, the only condition has effect `Deny` and requires the header `X-Bad: 1`, and the request has that header
- **THEN** the response status is 401

#### Scenario: Deny takes precedence over Permit

- **WHEN** a request satisfies both a `Permit` condition and a `Deny` condition
- **THEN** the response status is 401

### Requirement: Condition criteria

A security condition SHALL be able to check `requestHeaders`, `queryParams` and `formParams`, using plain values or the match operators supported by resources. All checks in a condition SHALL pass for it to be satisfied.

#### Scenario: One of two checks fails

- **WHEN** a condition requires a header and a query parameter, and the request has only the header
- **THEN** the condition is not satisfied

### Requirement: Evaluation order

The engine SHALL evaluate the root `security` section before system endpoint dispatch, configured interceptors and resources. It SHALL evaluate a resource's `security` section only once that resource has been selected to handle the request, after interceptors and before the resource's rate limiting, captures, steps and response.

#### Scenario: Rejected request

- **WHEN** a request is rejected with status 401 by the root `security` section
- **THEN** configured interceptors and resources are not processed

#### Scenario: Rejected by resource-level security

- **WHEN** a request is rejected with status 401 by the `security` section of the selected resource
- **THEN** the resource's captures, steps and response are not processed

#### Scenario: System endpoint credentials missing

- **WHEN** root security sets `default: Deny` and requires an authorisation header, and a client requests `/system/status` or `/system/store/NAME` without that header
- **THEN** the response status is 401 with the plain-text body `Unauthorised`
- **AND** the system endpoint is not processed

#### Scenario: System endpoint credentials present

- **WHEN** root security requires an authorisation header and the client supplies the required header
- **THEN** `/system/status` and permitted `/system/store` requests are processed as normal

#### Scenario: Rejected store mutation

- **WHEN** a client sends a `POST` or `DELETE` request to `/system/store` without satisfying root security
- **THEN** the response status is 401
- **AND** the stored data is unchanged

#### Scenario: Form parameter credentials for a system endpoint

- **WHEN** a root `Permit` condition checks `formParams` and a client supplies the required form body to a system endpoint
- **THEN** the condition is evaluated against the form body
- **AND** a permitted endpoint can still read the same request body

### Requirement: Resource-level security

A `security` section on a resource SHALL apply only to requests handled by that resource. A request handled by such a resource SHALL satisfy both the root `security` section, if any, and the resource's own section. This SHALL apply even when a specification-generated fallback also matches with a higher score.

#### Scenario: Other resource in the same configuration

- **WHEN** only the resource `/protected` has a `security` section with `default: Deny`, and a request to `/public` matches another resource
- **THEN** the request to `/public` is processed as normal

#### Scenario: Protected resource

- **WHEN** a request to `/protected` does not satisfy that resource's `Permit` condition
- **THEN** the response status is 401

#### Scenario: Root and resource-level security

- **WHEN** a request satisfies the resource's `security` section but not the root `security` section, which sets `default: Deny`
- **THEN** the response status is 401

#### Scenario: Generated fallback does not bypass resource security

- **WHEN** a configured resource with `default: Deny` matches a request and a specification-generated fallback also matches with a higher score
- **THEN** the response status is 401 with the plain-text body `Unauthorised`
- **AND** generated response content is not returned

### Requirement: Permit by default

When `security` does not set `default: Deny`, the engine SHALL reject only requests that satisfy a condition with effect `Deny`.

#### Scenario: No default set

- **WHEN** the `security` section omits `default` and the request satisfies none of its `Deny` conditions
- **THEN** requests are processed as normal
