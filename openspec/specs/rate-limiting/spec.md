# rate-limiting Specification

## Purpose

Defines how Imposter limits the number of requests being processed at the same time for a resource, to simulate throttling and overload.

## Requirements

### Requirement: Concurrency thresholds

The engine SHALL return a `concurrency` entry's response when the number of active requests for the resource, including the current one, is greater than the entry's `threshold`.

#### Scenario: At the threshold

- **WHEN** the threshold is 5 and the current request is the fifth active request
- **THEN** the resource's normal response is returned

#### Scenario: Above the threshold

- **WHEN** the threshold is 5 and the current request is the sixth active request
- **THEN** the entry's response is returned

### Requirement: Several thresholds

When more than one threshold is exceeded, the engine SHALL use the entry with the highest exceeded threshold, regardless of the order in which entries are listed.

#### Scenario: Two thresholds exceeded

- **WHEN** the thresholds are 3 and 7 and the current request is the eighth active request
- **THEN** the response for threshold 7 is returned

### Requirement: Limited requests are not counted

The engine SHALL NOT count a limited request as active, and SHALL NOT run the resource's captures, steps, passthrough or normal response for it.

#### Scenario: Limited request

- **WHEN** a request is limited
- **THEN** the resource's steps are not run

### Requirement: Release after response

The engine SHALL stop counting a request as active after its response has been written, or after its connection has been closed by a `fail: CloseConnection` response.

#### Scenario: Later request

- **WHEN** an active request finishes normally
- **THEN** one more request can be processed before the threshold is exceeded

#### Scenario: Connection closed

- **WHEN** the threshold is 2, the resource's response sets `fail: CloseConnection`, and three requests are sent one after another
- **THEN** the connection is closed for each of the three requests
- **AND** none of them receives the entry's response

### Requirement: Separate counters

The engine SHALL count requests separately for resources that differ in method, path, SOAP operation or other matching criteria.

#### Scenario: Same path, different header criteria

- **WHEN** two resources share a path but match different header values
- **THEN** requests to one do not count towards the other's threshold

### Requirement: Shared counters

The engine SHALL keep counters in the selected store backend, so that instances sharing a Redis or DynamoDB backend apply a threshold to their combined requests.

#### Scenario: Two instances using Redis

- **WHEN** two instances share a Redis backend and the threshold is 5
- **THEN** the threshold applies to the total number of active requests across both

### Requirement: Store errors

When the store returns an error while counting, the engine SHALL process the request without limiting it and log a warning.

#### Scenario: Store unavailable

- **WHEN** the store cannot be reached
- **THEN** the resource's normal response is returned
