# request-matching Specification

## Purpose

Defines how a request is compared with configured resources and how the resource that handles it is chosen.

## Requirements

### Requirement: Combined criteria

A resource SHALL match a request only when every type of criterion it declares is satisfied.

#### Scenario: One criterion fails

- **WHEN** a resource requires method `GET` and header `X-Env: test`, and the request is a `GET` without that header
- **THEN** the resource does not match

### Requirement: Method and path

The engine SHALL compare methods without regard to case and compare paths segment by segment, with literal segments compared exactly.

#### Scenario: Different segment count

- **WHEN** a resource path is `/users` and the request path is `/users/1`
- **THEN** the resource does not match

### Requirement: Path parameters

A path segment written as `{name}` SHALL match any single segment. Parameters SHALL also be allowed alongside literal text within a segment. `pathParams` SHALL restrict the accepted values.

#### Scenario: Parameter with literal text

- **WHEN** the resource path is `/changes/{id}.diff` and the request path is `/changes/123.diff`
- **THEN** the resource matches

#### Scenario: Parameter condition fails

- **WHEN** `pathParams` requires `id` to equal `1` and the request path supplies `2`
- **THEN** the resource does not match

### Requirement: Trailing wildcard

A path ending in `/*` SHALL match any request path that begins with the preceding segments.

#### Scenario: Nested path

- **WHEN** the resource path is `/files/*` and the request path is `/files/a/b.txt`
- **THEN** the resource matches

### Requirement: Parameter-only and wildcard paths

A resource or interceptor whose path consists only of path parameters, or only of a trailing wildcard, SHALL match a request whose path fits it, even when it declares no other criteria. Such a path SHALL count for less than a literal segment when choosing the best match.

#### Scenario: Parameter-only path

- **WHEN** the only resource has path `/{id}` and no other criteria, and the request path is `/abc`
- **THEN** the resource matches

#### Scenario: Wildcard-only path

- **WHEN** the only resource has path `/*` and no other criteria, and the request path is `/a/b/c`
- **THEN** the resource matches

#### Scenario: Literal path preferred

- **WHEN** one resource has path `/{id}`, another has path `/abc`, and the request path is `/abc`
- **THEN** the resource with path `/abc` handles the request

### Requirement: Headers, query and form parameters

The engine SHALL match `requestHeaders`, `queryParams` and `formParams` against the corresponding request values. Each entry SHALL be either a plain value compared exactly or a condition with an `operator` and `value`.

#### Scenario: Plain value

- **WHEN** a resource requires query parameter `page: "1"` and the request contains `?page=1`
- **THEN** the criterion is satisfied

### Requirement: Match operators

Conditions SHALL support `EqualTo`, `NotEqualTo`, `Exists`, `NotExists`, `Contains`, `NotContains`, `Matches` and `NotMatches`. `EqualTo` SHALL be used when no operator is given. An unknown operator SHALL NOT match.

#### Scenario: Regular expression

- **WHEN** a header condition uses `Matches` with value `^key-[0-9]+$` and the header is `key-12`
- **THEN** the criterion is satisfied

#### Scenario: Existence

- **WHEN** a header condition uses `NotExists` and the header is absent
- **THEN** the criterion is satisfied

### Requirement: Request body matching

The engine SHALL match the request body against a whole-body value, a JSONPath result or an XPath result. A body that cannot be parsed for the query SHALL NOT match.

#### Scenario: JSONPath

- **WHEN** a resource requires `jsonPath: $.name` to equal `Ada` and the body is `{"name":"Ada"}`
- **THEN** the criterion is satisfied

#### Scenario: Malformed JSON

- **WHEN** a resource declares a JSONPath condition and the body is not valid JSON
- **THEN** the resource does not match

### Requirement: XML namespaces

XPath body conditions SHALL use the namespaces in `system.xmlNamespaces` together with those in the condition. The condition's definition SHALL be used when both define the same prefix.

#### Scenario: System namespace

- **WHEN** `system.xmlNamespaces` defines the prefix `ns` and a condition uses `/ns:order/ns:id`
- **THEN** the XPath is evaluated using the configured namespace

### Requirement: Multiple body conditions

`requestBody.allOf` SHALL require every listed condition to match. `requestBody.anyOf` SHALL require at least one.

#### Scenario: Any of several conditions

- **WHEN** `requestBody.anyOf` lists two conditions and only the second matches
- **THEN** the criterion is satisfied

### Requirement: Expression matching

The engine SHALL evaluate template expressions listed under a resource's `allOf` or `anyOf` and compare each result with its condition. `allOf` SHALL require every expression to match and `anyOf` at least one.

#### Scenario: Store expression

- **WHEN** `allOf` requires `${stores.example.state}` to equal `ready` and the store holds `ready`
- **THEN** the criterion is satisfied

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
