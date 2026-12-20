# Spec Delta

## ADDED Requirements

### Requirement: Removing a header from a script
Passing `null` or `undefined` as the value to `withHeader` SHALL remove the named header instead of setting it to an empty value. Removal SHALL also allow a header of the same name in the response configuration to apply as a fallback.

#### Scenario: Remove a header with null
- **WHEN** a script calls `respond().withHeader("X-A", null)`
- **THEN** the response has no `X-A` header

#### Scenario: Remove a header with undefined
- **WHEN** a script calls `respond().withHeader("X-A", undefined)`
- **THEN** the response has no `X-A` header

#### Scenario: Remove a previously set header
- **WHEN** a script sets a header with `withHeader` and then calls `withHeader` with the same name and a `null` value
- **THEN** the response has no header of that name

#### Scenario: Removal allows a configured header to apply
- **WHEN** a script removes a header with `null` and the resource's response configuration defines a header of the same name
- **THEN** the configured header is applied

#### Scenario: Remove a header that was never set
- **WHEN** a script calls `withHeader` with `null` for a header name that was never set
- **THEN** the call has no effect on the response
