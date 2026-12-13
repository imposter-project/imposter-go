# grpc-mocking Specification

## Purpose

Defines how Imposter mocks unary gRPC services from protobuf definitions, using JSON or binary responses.

## Requirements

### Requirement: Service definitions

The `grpc` external plugin SHALL load the services in the files listed under `config.protoFiles`, resolving relative paths and imports against the configuration directory. It SHALL fail to start when none is listed or a file cannot be found or compiled.

#### Scenario: Missing file

- **WHEN** `protoFiles` refers to a file that does not exist
- **THEN** startup fails

### Requirement: gRPC requests

The plugin SHALL handle `POST` requests whose content type starts with `application/grpc`, and leave all others for other plugins to handle.

#### Scenario: Ordinary HTTP request

- **WHEN** a request has content type `application/json`
- **THEN** the plugin does not handle it

### Requirement: Method matching

Resources SHALL match a gRPC method by the path `/package.Service/Method`.

#### Scenario: Method path

- **WHEN** a resource sets `path: /store.PetStore/GetPet` and a client calls that method
- **THEN** the resource handles the call

### Requirement: Request conversion

The plugin SHALL convert an uncompressed protobuf request message to JSON, so that body matching, capture and templates can use its fields.

#### Scenario: Match a request field

- **WHEN** a resource requires `jsonPath: $.name` to equal `Ada` and the request message has that value
- **THEN** the resource matches

### Requirement: Response conversion

The plugin SHALL convert a JSON response body to the method's protobuf output message, ignoring unknown fields. It SHALL send a body that is not valid JSON unchanged as protobuf bytes.

#### Scenario: JSON response

- **WHEN** a resource returns JSON matching the output message
- **THEN** the client receives the equivalent protobuf message

#### Scenario: JSON cannot be converted

- **WHEN** a field in the JSON has a type that does not fit the output message
- **THEN** the gRPC status is 13 (`INTERNAL`)

### Requirement: gRPC status

The plugin SHALL return HTTP status 200 and send the gRPC status in the `Grpc-Status` trailer. A `statusCode` from 1 to 16 SHALL be used as the gRPC status, and any other value SHALL give status 0 (`OK`).

#### Scenario: Error status

- **WHEN** a resource sets `statusCode: 5`
- **THEN** the gRPC status is 5 (`NOT_FOUND`)

### Requirement: Unmatched methods

The plugin SHALL return gRPC status 12 (`UNIMPLEMENTED`) when no resource matches the call.

#### Scenario: No resource

- **WHEN** a client calls a method that has no matching resource
- **THEN** the gRPC status is 12
