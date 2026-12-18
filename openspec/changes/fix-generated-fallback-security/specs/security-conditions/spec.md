# Spec Delta

## MODIFIED Requirements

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
