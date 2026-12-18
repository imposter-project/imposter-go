# Spec Delta

## MODIFIED Requirements

### Requirement: Best match selection

When several configured resources match, the engine SHALL choose the one with the most satisfied criteria. On equal scores it SHALL prefer a path without a wildcard, then the first one. A resource generated from a specification SHALL be considered only when no configured resource matches; the same scoring and wildcard rules SHALL choose between generated resources.

#### Scenario: More specific resource

- **WHEN** two resources match on path and one of them also matches on a header
- **THEN** the resource that also matches on the header handles the request

#### Scenario: Equal scores

- **WHEN** two configured resources match equally
- **THEN** the first one handles the request
- **AND** a warning is logged

#### Scenario: Configured resource preferred over higher-scoring generated fallback

- **WHEN** a configured resource and a specification-generated fallback both match, and the fallback has the higher score
- **THEN** the configured resource handles the request

#### Scenario: Generated fallback without a configured match

- **WHEN** a specification-generated fallback matches and no configured resource matches
- **THEN** the generated fallback handles the request
