# websocket-mocking Specification

## Purpose

Defines how Imposter accepts WebSocket connections and sends mock messages on them.

## Requirements

### Requirement: Connection acceptance

The `websocket` plugin SHALL accept a WebSocket upgrade request from any origin when its path matches a configured resource. It SHALL leave other requests for other plugins to handle.

#### Scenario: Path matches

- **WHEN** a client opens a WebSocket connection to the path of a configured resource
- **THEN** the connection is accepted

#### Scenario: Path does not match

- **WHEN** no resource has a matching path
- **THEN** the plugin does not handle the request

### Requirement: Runtime restriction

The plugin SHALL return status 501 for an upgrade request on a connection that the runtime cannot take over, such as an HTTP/2 stream.

#### Scenario: Connection cannot be upgraded

- **WHEN** a matching upgrade request arrives on a connection that cannot be taken over
- **THEN** the response status is 501

### Requirement: Connection events

Resources SHALL be matched to the event given by `on`: `open`, `message` or `close`. The default SHALL be `message`, and any other value SHALL stop the engine from starting.

#### Scenario: Open event

- **WHEN** a resource sets `on: open` with a response and a client connects
- **THEN** the response is sent as a text message before any reply to a client message

#### Scenario: Close event

- **WHEN** a resource sets `on: close` with steps and the client disconnects
- **THEN** the steps are run
- **AND** no message is sent

### Requirement: Message matching

For text messages, the plugin SHALL use the message as the request body when matching `message` resources, and the original upgrade request for other criteria. It SHALL ignore messages that are not text.

#### Scenario: Message content

- **WHEN** a resource requires `jsonPath: $.type` to equal `ping` and the client sends `{"type":"ping"}`
- **THEN** the resource's response is sent

#### Scenario: No matching resource

- **WHEN** a message matches no resource
- **THEN** nothing is sent and the connection stays open

### Requirement: Several responses

A resource SHALL be able to declare a list of `responses`, each sent as a separate text message in order after its delay. Declaring both `response` and `responses` SHALL stop the engine from starting.

#### Scenario: Delayed messages

- **WHEN** a resource has two responses and the second has `delay.exact: 100`
- **THEN** two messages are sent in order, with the second delayed

### Requirement: Connection store

The `request` store SHALL be shared by all events on one connection and SHALL NOT be shared between connections.

#### Scenario: Value from an earlier message

- **WHEN** a value is captured from one message into the `request` store
- **THEN** a response to a later message on the same connection can use it

### Requirement: Connection schedules

A resource with `on: open` SHALL be able to declare `schedule` entries that run steps and send responses on an interval or cron schedule. They SHALL stop when the connection closes or their run limit is reached.

#### Scenario: Periodic message

- **WHEN** a matching `open` resource has a schedule with `every: 1s` and a response
- **THEN** a message is sent every second while the connection is open

#### Scenario: Schedule on another event

- **WHEN** a `message` resource declares `schedule`
- **THEN** the engine refuses to start

### Requirement: Combined configuration files

The engine SHALL combine all `websocket` configurations so that a connection can use the resources, interceptors and stores from every file.

#### Scenario: Resources in two files

- **WHEN** two files define resources for the same path and different messages
- **THEN** one connection receives replies from both
