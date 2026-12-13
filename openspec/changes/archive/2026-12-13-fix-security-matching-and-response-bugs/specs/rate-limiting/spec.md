# Spec Delta

## MODIFIED Requirements

### Requirement: Release after response

The engine SHALL stop counting a request as active after its response has been written, or after its connection has been closed by a `fail: CloseConnection` response.

#### Scenario: Later request

- **WHEN** an active request finishes normally
- **THEN** one more request can be processed before the threshold is exceeded

#### Scenario: Connection closed

- **WHEN** the threshold is 2, the resource's response sets `fail: CloseConnection`, and three requests are sent one after another
- **THEN** the connection is closed for each of the three requests
- **AND** none of them receives the entry's response
