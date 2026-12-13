# upstream-passthrough Specification

## Purpose

Defines how selected requests are forwarded to a real HTTP service so that only part of an API needs to be mocked.

## Requirements

### Requirement: Forwarding to a named upstream

When a matched resource sets `passthrough` to a name defined under `upstreams`, the engine SHALL forward the request's method, path, query string, headers and body to that upstream, and return its status, headers and body.

#### Scenario: Forwarded request

- **WHEN** `GET /users?page=2` matches a resource with `passthrough: backend`
- **THEN** the upstream receives `GET /users?page=2`
- **AND** the client receives the upstream's response

#### Scenario: Upstream error status

- **WHEN** the upstream returns status 503
- **THEN** the client receives status 503 and the upstream's body

### Requirement: Path joining

The engine SHALL put the path of the upstream URL before the request path, with a single slash where they join.

#### Scenario: Upstream with a path

- **WHEN** the upstream URL is `http://api/v1/` and the request path is `/users`
- **THEN** the request is sent to `http://api/v1/users`

### Requirement: Response processing bypassed

The engine SHALL NOT apply the resource's response, steps, captures or templating to a forwarded request. It SHALL log a warning at startup when a response or steps are configured alongside `passthrough`.

#### Scenario: Response also configured

- **WHEN** a resource declares both `passthrough` and `response`
- **THEN** the upstream's response is returned

### Requirement: Headers not forwarded

The engine SHALL NOT forward `Accept-Encoding`, `Host`, `Connection`, `Keep-Alive`, `Proxy-Authenticate`, `Proxy-Authorization`, `TE`, `Trailers`, `Transfer-Encoding` or `Upgrade` headers in either direction.

#### Scenario: Host header

- **WHEN** a request is forwarded
- **THEN** the `Host` header sent to the upstream comes from the upstream URL

### Requirement: Optional forwarding headers

The engine SHALL add `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto` and `Via` to forwarded requests only when `IMPOSTER_PASSTHROUGH_FORWARDED_HEADERS` is `true`.

#### Scenario: Existing client address header

- **WHEN** the option is enabled and the request already has `X-Forwarded-For`
- **THEN** the client's address is added to the end of the existing value

### Requirement: Upstream failure

The engine SHALL return status 502 when the upstream cannot be reached or does not respond within `IMPOSTER_PASSTHROUGH_TIMEOUT`, which SHALL default to 30 seconds.

#### Scenario: Upstream unavailable

- **WHEN** the connection to the upstream is refused
- **THEN** the response status is 502

### Requirement: Upstream validation

The engine SHALL refuse to start when a resource refers to an undefined upstream, or when an upstream URL has no scheme or host.

#### Scenario: Undefined upstream

- **WHEN** a resource declares `passthrough: missing` and no such upstream is defined
- **THEN** startup fails with an error naming the upstream

### Requirement: System endpoints

The engine SHALL NOT forward requests to `/system/status` or `/system/store`.

#### Scenario: Status request

- **WHEN** a resource with path `/system/*` declares `passthrough` and a client requests `/system/status`
- **THEN** Imposter returns its own status response
