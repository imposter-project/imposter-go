# openapi-mocking Specification

## Purpose

Defines how Imposter serves mock responses from OpenAPI and Swagger specifications.

## Requirements

### Requirement: Supported specifications

The `openapi` plugin SHALL accept Swagger/OpenAPI 2.0, OpenAPI 3.0 and OpenAPI 3.1 specifications given by `specFile`, as a local path or an HTTP or HTTPS URL.

#### Scenario: Remote specification

- **WHEN** `specFile` is an HTTPS URL
- **THEN** the specification is downloaded at startup and its operations are served

#### Scenario: Download failure

- **WHEN** the URL returns a status other than 200
- **THEN** startup fails

### Requirement: Operation paths

The plugin SHALL serve each operation at its path, preceded by the path of the first server URL for OpenAPI 3, or by `basePath` for version 2. It SHALL omit this prefix when `stripServerPath` is true.

#### Scenario: Server path included

- **WHEN** the first server URL is `https://example.com/v1` and the specification defines `/pets`
- **THEN** the operation is served at `/v1/pets`

#### Scenario: Server path removed

- **WHEN** `stripServerPath: true` is also set
- **THEN** the operation is served at `/pets`

### Requirement: Default response selection

For an operation, with or without response content, the plugin SHALL by default use the lowest declared status code that is 200 or above. It SHALL treat the specification's `default` response as status 200 unless a 200 response is declared.

#### Scenario: Created response

- **WHEN** an operation declares 201 and 404 responses that have content
- **THEN** the default response status is 201

#### Scenario: Response without content

- **WHEN** an OpenAPI 3 operation declares only a 204 response, without `content`
- **THEN** the response status is 204

### Requirement: Responses without content

When the selected response in the specification declares no content, the plugin SHALL return an empty body, for both OpenAPI 3 and Swagger 2.0 specifications.

#### Scenario: Accepted without content

- **WHEN** an operation declares only a 202 response, without content or a schema
- **THEN** the response status is 202
- **AND** the response body is empty

### Requirement: Content negotiation

The plugin SHALL use a response whose media type is contained in the request's `Accept` header. A request with no `Accept` header, or with `*/*`, SHALL be accepted for any media type.

#### Scenario: No matching media type

- **WHEN** an operation offers only `application/json`, the request has `Accept: text/xml`, and no configured resource matches
- **THEN** the response status is 404

### Requirement: Examples from the specification

The plugin SHALL return an example from the specification when one exists for the response. `response.exampleName` SHALL select a named example.

#### Scenario: Named example

- **WHEN** the specification has examples `cat` and `dog`, and a matching resource sets `exampleName: dog`
- **THEN** the `dog` example is returned

### Requirement: Examples from schemas

When there is no example for the response, the plugin SHALL generate one from its schema, using schema examples and the first `enum` value where present. It SHALL merge `allOf` schemas and use the first schema of `oneOf` or `anyOf`.

#### Scenario: Object schema

- **WHEN** a response schema is an object with a string property `a` and an integer property `n`, without examples
- **THEN** the generated response contains values of those types for `a` and `n`

### Requirement: Response headers from the specification

For OpenAPI 3 responses with content, the plugin SHALL add the headers declared in the specification, with example or generated values.

#### Scenario: Declared header

- **WHEN** a 200 response declares the header `X-Rate-Limit` with example `10`
- **THEN** the response contains `X-Rate-Limit: 10`

### Requirement: Configured resources

Configured resources and interceptors SHALL be able to change the response of an operation in the specification.

#### Scenario: Response changed for one request

- **WHEN** a configured resource matches an operation's path with a query parameter and sets its own status and content
- **THEN** matching requests receive the configured response
- **AND** other requests receive the default response

### Requirement: Request validation

When `validation.request` is `true` or `fail`, the plugin SHALL reject requests that do not conform to the specification with status 400 and a JSON list of errors. With `log` it SHALL only log the errors, and with `false` or `ignore` it SHALL not validate.

#### Scenario: Invalid request rejected

- **WHEN** `validation.request: fail` is set and a required property is missing from the body
- **THEN** the response status is 400
- **AND** the body has a `message` and an `errors` list

#### Scenario: Invalid request logged

- **WHEN** `validation.request: log` is set and the request is invalid
- **THEN** the errors are logged
- **AND** the mock response is returned

### Requirement: Default validation behaviour

When a configuration has a `validation` section without a `request` setting, the plugin SHALL use `IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR`, or not validate when that is unset.

#### Scenario: Default set by environment

- **WHEN** the `validation` section omits `request` and the variable is `fail`
- **THEN** invalid requests are rejected with status 400

### Requirement: References to other files

The plugin SHALL resolve `$ref` references to local files for specifications loaded from local paths unless `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is `false`. For URL-backed specifications, it SHALL resolve local file references only when that variable is explicitly `true`, and SHALL confine them to relative paths within the configuration directory. It SHALL resolve remote references only when `IMPOSTER_OPENAPI_ALLOW_REMOTE_REFS` is `true` or `config.externalBaseURL` is set.

#### Scenario: Local file reference

- **WHEN** a specification loaded from a local path refers to a schema in a file next to it and the variables are unset
- **THEN** the schema is resolved relative to the specification file

#### Scenario: Local file reference disabled

- **WHEN** a specification loaded from a local path refers to another local file and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is `false`
- **THEN** the file reference is not resolved

#### Scenario: Downloaded file reference disabled by default

- **WHEN** a URL-backed specification refers to a local file and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is unset
- **THEN** the file reference is not resolved and the file contents are not exposed in a response

#### Scenario: Downloaded file reference explicitly enabled

- **WHEN** a URL-backed specification refers to a schema in the configuration directory and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is explicitly `true`
- **THEN** the schema is resolved relative to the configuration directory

#### Scenario: Absolute downloaded file reference rejected

- **WHEN** a URL-backed specification uses an absolute local file reference, including when file references are explicitly enabled
- **THEN** the reference is rejected and the file contents are not exposed

#### Scenario: Traversing downloaded file reference rejected

- **WHEN** a URL-backed specification uses a relative reference that escapes the configuration directory and file references are explicitly enabled
- **THEN** the reference is rejected and the file contents are not exposed

#### Scenario: Symbolic link escape rejected

- **WHEN** a URL-backed specification refers to a symbolic link in the configuration directory that targets a file outside it and file references are explicitly enabled
- **THEN** the reference is rejected and the target contents are not exposed
