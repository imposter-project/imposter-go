# cors Specification

## Purpose

Defines how Imposter answers cross-origin requests from browsers when CORS is configured.

## Requirements

### Requirement: Opt-in CORS

The engine SHALL add CORS headers and answer preflight requests only when a loaded configuration has a `cors` section. When several have one, the first SHALL apply to all requests.

#### Scenario: Not configured

- **WHEN** no configuration has a `cors` section
- **THEN** no CORS headers are added by the engine

### Requirement: Allowed origins

`allowOrigins` SHALL accept a list of origins, `all` to return the request's origin, or `*` to return a literal `*`. A request from an origin that is not allowed SHALL NOT receive `Access-Control-Allow-Origin`.

#### Scenario: Listed origin

- **WHEN** `allowOrigins` contains `http://localhost:3000` and the request has that origin
- **THEN** `Access-Control-Allow-Origin` is `http://localhost:3000`
- **AND** the `Vary` header is `Origin`

#### Scenario: Origin not listed

- **WHEN** the request origin is not in the list
- **THEN** the response has no `Access-Control-Allow-Origin` header

### Requirement: Preflight requests

When CORS is configured, the engine SHALL answer an `OPTIONS` request that has an `Origin` header with status 204, without matching resources. Without an `Origin` header it SHALL return 400.

#### Scenario: Preflight request

- **WHEN** a browser sends a preflight request
- **THEN** the response status is 204
- **AND** the response contains the CORS preflight headers

### Requirement: Preflight headers

The preflight response SHALL use `allowMethods`, `allowHeaders` and `maxAge`. By default it SHALL allow `GET, POST, PUT, DELETE, PATCH, OPTIONS`, return the requested headers as allowed, and use a maximum age of 86400 seconds.

#### Scenario: Default headers

- **WHEN** `allowHeaders` is not set and the request asks for `X-Custom`
- **THEN** `Access-Control-Allow-Headers` is `X-Custom`

### Requirement: Credentials

The engine SHALL send `Access-Control-Allow-Credentials: true` only when `allowCredentials` is true.

#### Scenario: Credentials allowed

- **WHEN** `allowCredentials: true` is set
- **THEN** cross-origin responses contain `Access-Control-Allow-Credentials: true`
