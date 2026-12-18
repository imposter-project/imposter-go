# response-generation Specification

## Purpose

Defines how the status, headers, body, delay and simulated failures of a mock response are produced.

## Requirements

### Requirement: Status code

The engine SHALL return the configured `statusCode`, or 200 when none is set.

#### Scenario: No status configured

- **WHEN** a matched resource configures only `content`
- **THEN** the response status is 200

### Requirement: Response content

The engine SHALL return the configured `content`, or the contents of the configured `file`. When both are set, the file SHALL be used.

#### Scenario: Response from a file

- **WHEN** a resource configures `file: users.json`
- **THEN** the response body is the contents of `users.json`

#### Scenario: Missing file

- **WHEN** the configured response file does not exist
- **THEN** the response status is 404

### Requirement: File access restriction

The engine SHALL NOT serve a response file located outside the configuration directory.

#### Scenario: Path outside the directory

- **WHEN** a response file resolves to a path outside the configuration directory
- **THEN** the response status is 500
- **AND** the file contents are not returned

### Requirement: Directory responses

When a response sets `dir`, the engine SHALL return the file in that directory corresponding to the part of the request path matched by the resource's trailing wildcard. It SHALL return `index.html` when that part is empty or ends with a slash.

#### Scenario: File within the directory

- **WHEN** the resource path is `/site/*` with `dir: public` and the request path is `/site/css/main.css`
- **THEN** the response is the contents of `public/css/main.css`

#### Scenario: Path without a wildcard

- **WHEN** a resource sets `dir` but its path does not end in `/*`
- **THEN** the response status is 500

### Requirement: Directory response file access restriction

The engine SHALL NOT serve a directory response file located outside the configured `dir`, even when that file remains inside the configuration directory.

#### Scenario: Encoded parent segment selects a sibling file

- **WHEN** a resource path is `/public/*` with `dir: public` and the request path contains an encoded parent segment that resolves to `imposter-config.yaml` beside `public`
- **THEN** the response status is 500
- **AND** the contents of `imposter-config.yaml` are not returned

#### Scenario: File remains within the configured directory

- **WHEN** a resource path is `/public/*` with `dir: public` and the request path is `/public/css/main.css`
- **THEN** the response is the contents of `public/css/main.css`

### Requirement: Content type

When no `Content-Type` is set and the response has a body, the engine SHALL derive it from the response file's extension, using `application/octet-stream` for an unknown extension. For inline content it SHALL use `application/json`.

#### Scenario: Inline content

- **WHEN** a resource returns inline content and no `Content-Type` header
- **THEN** the response content type is `application/json`

### Requirement: Simulated delay

The engine SHALL wait before responding for the number of milliseconds in `delay.exact`, or for a random time between `delay.min` and `delay.max`.

#### Scenario: Exact delay

- **WHEN** a response sets `delay.exact: 500`
- **THEN** the response is sent after at least 500 milliseconds

### Requirement: Simulated failure

The engine SHALL support the `fail` values `EmptyResponse`, which returns no body, and `CloseConnection`, which closes the connection without sending a response.

#### Scenario: Empty response

- **WHEN** a response sets `fail: EmptyResponse` and `statusCode: 503`
- **THEN** the response has status 503 and no body

#### Scenario: Closed connection

- **WHEN** a response sets `fail: CloseConnection` and the runtime supports closing the connection
- **THEN** the connection is closed with no HTTP response

### Requirement: Script values take precedence

A status code, header, body, file, delay or failure set by a script SHALL take precedence over the corresponding value in the configured response.

#### Scenario: Script sets the status

- **WHEN** a script calls `withStatusCode(201)` and the resource configures `statusCode: 200`
- **THEN** the response status is 201

### Requirement: Unmatched requests

When no configuration handles a request, the engine SHALL return status 404 with an HTML page that lists the available REST resources and SOAP operations.

#### Scenario: Unknown path

- **WHEN** a request matches no resource
- **THEN** the response status is 404
- **AND** the page names the requested method and path
