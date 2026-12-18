# Spec Delta

## MODIFIED Requirements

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
