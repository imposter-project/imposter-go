# data-capture Specification

## Purpose

Defines how values from a request or remote response are saved to a store for use later in the same request or in later requests.

## Requirements

### Requirement: Capture sources

The engine SHALL capture a value from a path parameter, query parameter, form parameter, request header, template expression, constant, or a JSONPath or XPath query on the request body.

#### Scenario: Capture a query parameter

- **WHEN** a capture named `userId` sets `queryParam: id` and the request contains `?id=5`
- **THEN** the value `5` is stored under `userId`

#### Scenario: Capture from the body

- **WHEN** a capture sets `requestBody.jsonPath: $.name` and the body is `{"name":"Ada"}`
- **THEN** the value `Ada` is stored

### Requirement: Capture destination

The engine SHALL save a captured value in the store named by `store`, or in the request store when none is given.

#### Scenario: Default store

- **WHEN** a capture does not set `store`
- **THEN** the value is available only while the same request is processed

#### Scenario: Named store

- **WHEN** a capture sets `store: example`
- **THEN** the value is available to later requests

### Requirement: Item key

The engine SHALL use the capture's name as the item key, unless `key` is configured, in which case the key SHALL be taken from that source.

#### Scenario: Key from the request

- **WHEN** a capture sets `key.pathParam: id` and the request supplies `id` as `42`
- **THEN** the captured value is stored under `42`

### Requirement: Skipped captures

The engine SHALL NOT store anything when a capture sets `enabled: false` or the captured value is empty.

#### Scenario: Empty value

- **WHEN** a capture reads a header that the request does not contain
- **THEN** no item is stored

### Requirement: Capture before response

The engine SHALL capture a matched resource's request data before it runs the resource's steps and produces its response.

#### Scenario: Captured value in the response

- **WHEN** a resource captures a value and its templated response refers to it
- **THEN** the response contains the captured value
