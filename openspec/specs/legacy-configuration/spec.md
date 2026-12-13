# legacy-configuration Specification

## Purpose

Defines the opt-in conversion of older Imposter configuration formats to the current format, for backwards compatibility.

## Requirements

### Requirement: Opt-in support

The engine SHALL convert legacy configuration only when `IMPOSTER_SUPPORT_LEGACY_CONFIG` is `true`. Support SHALL be disabled by default.

#### Scenario: Support disabled

- **WHEN** a configuration uses the root-level fields `path` and `response` and the variable is unset
- **THEN** no resource is created from those fields

### Requirement: Root-level resource

When legacy support is enabled, the engine SHALL convert root-level `path`, `method`, `contentType` and `response` fields into a resource.

#### Scenario: Root-level response

- **WHEN** the root declares `path: /hello`, `contentType: text/plain` and `response.staticData: Hi`
- **THEN** a request to `/hello` returns `Hi` with content type `text/plain`

### Requirement: Deprecated resource fields

When legacy support is enabled, the engine SHALL treat `contentType` as the `Content-Type` response header, `staticFile` as `file`, `staticData` as `content`, and `scriptFile` as a JavaScript step.

#### Scenario: Deprecated response file

- **WHEN** a resource response declares `staticFile: response.json`
- **THEN** the response is read from `response.json`

#### Scenario: Deprecated script file

- **WHEN** a resource response declares `scriptFile: transform.js`
- **THEN** the script runs as a step of that resource

### Requirement: Colon path parameters

When legacy support is enabled, the engine SHALL convert resource path segments written as `:name` to `{name}`.

#### Scenario: Colon parameter

- **WHEN** a resource path is `/users/:id`
- **THEN** a request to `/users/42` matches with path parameter `id` set to `42`

### Requirement: Deprecated script functions

When legacy support is enabled, scripts SHALL be able to use `logger` as an alias of `console`, and `respond().withData()` as an alias of `withContent()`.

#### Scenario: Deprecated response function

- **WHEN** a script calls `respond().withData("ok")`
- **THEN** the response body is `ok`
