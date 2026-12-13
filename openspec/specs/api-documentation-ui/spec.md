# api-documentation-ui Specification

## Purpose

Defines the web pages supplied by the `swaggerui` and `wsdlweb` external plugins for browsing mocked APIs.

## Requirements

### Requirement: OpenAPI browser

The `swaggerui` plugin SHALL serve Swagger UI at `/_spec/`, listing the `specFile` of every loaded configuration. `IMPOSTER_OPENAPI_SPEC_PATH_PREFIX` SHALL change the path.

#### Scenario: Open the page

- **WHEN** a user opens `/_spec/`
- **THEN** Swagger UI lists the loaded specifications

### Requirement: Specification server address

The `swaggerui` plugin SHALL serve each local specification file as JSON with the Imposter server URL as the first server for OpenAPI 3, or as the host and base path for version 2.

#### Scenario: OpenAPI 3 specification

- **WHEN** the server URL is `http://localhost:8080`
- **THEN** the first entry under `servers` in the served specification is `http://localhost:8080`

### Requirement: WSDL browser

The `wsdlweb` plugin SHALL serve a WSDL viewer at `/_wsdl/`, listing the `wsdlFile` of every loaded configuration. It SHALL serve the WSDL files unchanged as `application/xml`. `IMPOSTER_WSDL_SPEC_PATH_PREFIX` SHALL change the path.

#### Scenario: Open the page

- **WHEN** a user opens `/_wsdl/`
- **THEN** the viewer lists the loaded WSDL files

### Requirement: Redirect to the page

Both plugins SHALL redirect a request for the path without its trailing slash to the path with it, including any base path in the server URL.

#### Scenario: Server URL with a base path

- **WHEN** the server URL is `https://example.com/mocks` and a user requests `/_spec`
- **THEN** the browser is redirected to `/mocks/_spec/`

### Requirement: Read-only pages

Both plugins SHALL return status 405 for methods other than `GET` and status 404 for files that do not exist, unless a configured resource handles the request.

#### Scenario: POST request

- **WHEN** a client sends a `POST` request to `/_spec/`
- **THEN** the response status is 405
