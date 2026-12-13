# http-server Specification

## Purpose

Defines how Imposter runs as a standalone HTTP server, including its address, TLS, protocol versions, status endpoint and logging.

## Requirements

### Requirement: Listening port

The server SHALL listen on the port in `IMPOSTER_PORT`, or 8080 when it is unset.

#### Scenario: Default port

- **WHEN** `IMPOSTER_PORT` is unset
- **THEN** the server listens on port 8080

### Requirement: Server URL

The engine SHALL use `IMPOSTER_SERVER_URL` as its public URL. When it is unset, the URL SHALL be `http://localhost`, or `https://localhost` with TLS, followed by the port unless the port is 80 or 443.

#### Scenario: Default URL with TLS

- **WHEN** TLS is enabled, the port is 8443 and `IMPOSTER_SERVER_URL` is unset
- **THEN** the server URL is `https://localhost:8443`

### Requirement: TLS

The server SHALL use TLS when both `IMPOSTER_TLS_CERT_FILE` and `IMPOSTER_TLS_KEY_FILE` are set. When only one is set, it SHALL log a warning and start without TLS.

#### Scenario: Only the certificate set

- **WHEN** `IMPOSTER_TLS_CERT_FILE` is set and `IMPOSTER_TLS_KEY_FILE` is not
- **THEN** a warning is logged
- **AND** the server starts without TLS

### Requirement: HTTP versions

The server SHALL support HTTP/1.1 and HTTP/2, both with and without TLS. When `IMPOSTER_HTTP2_ENABLED` is `false`, it SHALL support HTTP/1.1 only.

#### Scenario: HTTP/2 without TLS

- **WHEN** TLS is not configured and a client connects using cleartext HTTP/2
- **THEN** the request is served over HTTP/2

### Requirement: Status endpoint

`GET /system/status` SHALL return status 200 and a JSON object containing `status` set to `ok` and the engine's `version`. Other methods SHALL return 405.

#### Scenario: Health check

- **WHEN** a client sends `GET /system/status`
- **THEN** the response contains `"status":"ok"`

### Requirement: Log level

The engine SHALL write log messages at or above the level in `IMPOSTER_LOG_LEVEL`: `TRACE`, `DEBUG`, `INFO`, `WARN` or `ERROR`. The level SHALL be `DEBUG` when it is unset or not recognised.

#### Scenario: Warnings and errors only

- **WHEN** `IMPOSTER_LOG_LEVEL=WARN` is set
- **THEN** INFO messages are not written

### Requirement: Version option

The engine SHALL print its version and exit successfully when the first argument is `--version`.

#### Scenario: Print the version

- **WHEN** the engine is run with `--version`
- **THEN** the version is printed and no server is started

### Requirement: Startup failure

The process SHALL log an error and exit with a non-zero code when it cannot start.

#### Scenario: Invalid configuration

- **WHEN** the configuration fails validation
- **THEN** an error is logged
- **AND** the exit code is not zero

### Requirement: Shutdown

On SIGINT or SIGTERM, the engine SHALL stop its schedules and external plugin processes before it exits.

#### Scenario: Process terminated

- **WHEN** the process receives SIGTERM while external plugins are running
- **THEN** the plugin processes are stopped
