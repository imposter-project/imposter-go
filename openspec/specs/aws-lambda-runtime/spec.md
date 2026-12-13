# aws-lambda-runtime Specification

## Purpose

Defines how Imposter runs as an AWS Lambda function and converts Lambda events to and from HTTP.

## Requirements

### Requirement: Runtime detection

The engine SHALL run as a Lambda function, in place of the HTTP server, when `AWS_LAMBDA_FUNCTION_NAME` is set.

#### Scenario: Running in Lambda

- **WHEN** `AWS_LAMBDA_FUNCTION_NAME` is set by the Lambda runtime
- **THEN** the engine handles Lambda events and does not open a port

### Requirement: Configuration directory

The engine SHALL load configuration from `/var/task/config` when running in Lambda with `IMPOSTER_CONFIG_DIR` unset.

#### Scenario: Bundled configuration

- **WHEN** the deployment package contains a `config` directory and `IMPOSTER_CONFIG_DIR` is unset
- **THEN** the bundled configuration is loaded

### Requirement: Supported events

The engine SHALL handle API Gateway proxy events, and Function URL or API Gateway HTTP API version 2 events. It SHALL return status 400 for any other event.

#### Scenario: Unsupported event

- **WHEN** the function receives an event that has no HTTP method
- **THEN** the response status is 400

### Requirement: Request conversion

The engine SHALL keep the method, path, query parameters, headers, cookies and body of the event, including repeated query parameters and headers in API Gateway proxy events. It SHALL decode a body marked as base64-encoded.

#### Scenario: Repeated query parameter

- **WHEN** an API Gateway proxy event contains two values for `tag`
- **THEN** the request contains both values

#### Scenario: Invalid encoded body

- **WHEN** a body marked as base64-encoded cannot be decoded
- **THEN** the response status is 400

### Requirement: Binary responses

The engine SHALL base64-encode a response body that is binary and mark the Lambda response accordingly. It SHALL return text bodies unchanged.

#### Scenario: Image response

- **WHEN** a mock returns a PNG file
- **THEN** the body is base64-encoded and `isBase64Encoded` is true

### Requirement: Unsupported features

The engine SHALL log a warning at startup when a configuration uses top-level schedules or the `websocket` plugin, and SHALL NOT run those schedules in Lambda.

#### Scenario: Schedules configured

- **WHEN** a configuration loaded in Lambda has top-level schedules
- **THEN** a warning is logged and the schedules do not run
