# interceptors Specification

## Purpose

Defines rules that run before resources are matched, allowing a configuration to capture data, prepare or end a response.

## Requirements

### Requirement: Evaluation before resources

The engine SHALL evaluate interceptors in the order they are configured before it matches resources. Interceptors SHALL use the same matching criteria as resources.

#### Scenario: Interceptor and resource both match

- **WHEN** a request matches an interceptor with `continue: true` and a resource
- **THEN** the interceptor's actions are performed before the resource is processed

### Requirement: Interceptor actions

A matching interceptor SHALL capture request data, then run its steps, then process its response, for whichever of these are configured.

#### Scenario: Captured value used in the response

- **WHEN** an interceptor captures a header and its templated response refers to the captured value
- **THEN** the response contains the header value

### Requirement: Continuing or stopping

When an interceptor has `continue: true`, the engine SHALL go on to the next interceptor and then to resources. Otherwise the request SHALL be complete once the interceptor is processed.

#### Scenario: Stop processing

- **WHEN** a matching interceptor returns status 403 and does not set `continue`
- **THEN** the client receives status 403
- **AND** no resource is processed

#### Scenario: Continue processing

- **WHEN** an interceptor with `continue: true` sets a response header and a resource then returns content
- **THEN** the response contains both the header and the content

### Requirement: Unsupported interceptor settings

The engine SHALL refuse to start when an interceptor declares `responses` or `schedule`. It SHALL ignore `passthrough` on an interceptor and log a warning.

#### Scenario: Passthrough on an interceptor

- **WHEN** an interceptor declares `passthrough`
- **THEN** the engine starts and logs a warning
- **AND** requests matching the interceptor are not forwarded because of it
