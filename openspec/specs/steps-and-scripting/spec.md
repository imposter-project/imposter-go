# steps-and-scripting Specification

## Purpose

Defines the steps that can run while a request is processed, including JavaScript scripts and calls to remote HTTP services.

## Requirements

### Requirement: Step order

The engine SHALL run the steps of a matched resource or interceptor in the order configured, after request data is captured and before the configured response is processed.

#### Scenario: Value passed between steps

- **WHEN** the first step stores a value and the second reads it
- **THEN** the second step receives the stored value

### Requirement: Step failure

When a step fails, the engine SHALL run no further steps and SHALL return status 500.

#### Scenario: Script error

- **WHEN** a script throws an exception while handling a REST request
- **THEN** the response status is 500
- **AND** later steps are not run

### Requirement: Script source

A `script` step SHALL run JavaScript from its inline `code`, or from its `file` when there is no inline code. Other languages SHALL be rejected, and script files SHALL be within the configuration directory.

#### Scenario: Script file

- **WHEN** a step sets `type: script` and `file: respond.js`
- **THEN** `respond.js` is run

### Requirement: Request data in scripts

Scripts SHALL be able to read `context.request`, which contains `method`, `path`, `uri`, `body`, `headers`, `queryParams`, `pathParams` and `formParams`.

#### Scenario: Read a query parameter

- **WHEN** a script reads `context.request.queryParams.name` for a request containing `?name=Ada`
- **THEN** the value is `Ada`

### Requirement: Response functions

Scripts SHALL be able to call `respond()` and chain `withStatusCode`, `withContent`, `withFile`, `withHeader`, `withEmpty`, `withDelay`, `withDelayRange` and `withFailure` to set the response.

#### Scenario: Response from a script

- **WHEN** a script calls `respond().withStatusCode(201).withContent("created")` and the resource has no configured response
- **THEN** the response has status 201 and body `created`

### Requirement: Control of the configured response

`respond().skipDefaultBehaviour()` SHALL stop the configured response from being processed. `respond().usingDefaultBehaviour()` SHALL allow it.

#### Scenario: Configured response skipped

- **WHEN** a script sets the content and calls `skipDefaultBehaviour()`
- **THEN** the configured response is not processed

### Requirement: Stores in scripts

Scripts SHALL be able to call `stores.open(name)` and use `save`, `load`, `loadAsJson`, `loadAll`, `delete` and `hasItemWithKey` on the result.

#### Scenario: Save and load

- **WHEN** a script saves `5` under `count` in the store `example`
- **THEN** a later script can load that value from `example`

### Requirement: Other script variables

Scripts SHALL be able to use `console` for logging, `random` for random values, `env` for environment variables and `config.dir` for the configuration directory.

#### Scenario: Environment variable

- **WHEN** the environment variable `STAGE` is `test`
- **THEN** `env.STAGE` is `test` in a script

### Requirement: Remote step request

A `remote` step SHALL send an HTTP request with the configured `url`, `method`, `headers` and `body`, replacing placeholders in the URL, header values and body. When there is a body and no content type, it SHALL send `Content-Type: application/json`.

#### Scenario: Templated URL

- **WHEN** a remote step's URL contains `${context.request.queryParams.id}`
- **THEN** the request is sent to the URL with the value filled in

### Requirement: Remote step response

Captures on a `remote` step SHALL be able to use `${context.response.body}`, `${context.response.statusCode}` and `${context.response.headers.NAME}`.

#### Scenario: Capture a remote field

- **WHEN** a remote service returns `{"id":9}` and the step captures `${context.response.body:$.id}`
- **THEN** the value `9` is stored

### Requirement: Remote step timeout

Remote steps SHALL fail when they exceed the duration in `IMPOSTER_REMOTE_STEP_TIMEOUT`, or 30 seconds when it is unset or invalid.

#### Scenario: Slow remote service

- **WHEN** the timeout is `2s` and the service takes longer to respond
- **THEN** the step fails
