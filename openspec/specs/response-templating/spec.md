# response-templating Specification

## Purpose

Defines the placeholder syntax used to insert request data, stored data and generated values into responses and other templated settings.

## Requirements

### Requirement: Opt-in response templating

The engine SHALL replace placeholders in response content and files only when the response sets `template: true`.

#### Scenario: Templating not enabled

- **WHEN** a response contains `${context.request.method}` and does not set `template`
- **THEN** the placeholder is returned unchanged

### Requirement: Request placeholders

Templates SHALL support `${context.request.X}` where X is `method`, `path`, `uri`, `body`, `queryParams.NAME`, `headers.NAME`, `pathParams.NAME` or `formParams.NAME`.

#### Scenario: Path parameter

- **WHEN** the resource path is `/users/{id}`, the template is `User ${context.request.pathParams.id}` and the request path is `/users/7`
- **THEN** the response is `User 7`

#### Scenario: Multipart form field

- **WHEN** the request is `multipart/form-data` with a text field `name`
- **THEN** `${context.request.formParams.name}` returns the value of the field

### Requirement: Store placeholders

Templates SHALL replace `${stores.STORE.KEY}` with the stored value. Values that are not strings SHALL be written as JSON.

#### Scenario: Object value

- **WHEN** the store `example` holds the object `{"a":1}` under `item`
- **THEN** `${stores.example.item}` is replaced with `{"a":1}`

### Requirement: Date and time placeholders

Templates SHALL support `${datetime.now.X}` where X is `iso8601_date`, `iso8601_datetime`, `millis` or `nanos`.

#### Scenario: Current date

- **WHEN** a template contains `${datetime.now.iso8601_date}`
- **THEN** it is replaced with the current date formatted as `YYYY-MM-DD`

### Requirement: Random placeholders

Templates SHALL support `${random.X(...)}` where X is `alphabetic`, `alphanumeric`, `any`, `numeric` or `uuid`. `length` SHALL default to 1 and apply to all except `uuid`. `uppercase` SHALL default to false and `chars` SHALL set the characters used by `any`.

#### Scenario: Random digits

- **WHEN** a template contains `${random.numeric(length=6)}`
- **THEN** it is replaced with six random digits

### Requirement: Server placeholders

Templates SHALL replace `${system.server.port}` and `${system.server.url}` with the configured server port and URL.

#### Scenario: Server URL

- **WHEN** `IMPOSTER_SERVER_URL` is `https://mocks.example.com`
- **THEN** `${system.server.url}` is replaced with `https://mocks.example.com`

### Requirement: Default values

A placeholder ending in `:-default` SHALL be replaced with the default when its value is empty. An empty value without a default SHALL be replaced with an empty string.

#### Scenario: Missing query parameter

- **WHEN** a template contains `${context.request.queryParams.name:-guest}` and the request has no `name` parameter
- **THEN** it is replaced with `guest`

### Requirement: Queries on values

A placeholder ending in `:` followed by a JSONPath or XPath expression SHALL be replaced with the result of running that expression on the value.

#### Scenario: JSONPath on the request body

- **WHEN** a template contains `${context.request.body:$.user.name}` and the body is `{"user":{"name":"Ada"}}`
- **THEN** it is replaced with `Ada`

### Requirement: Unknown placeholders

The engine SHALL leave a placeholder unchanged when its category is not recognised.

#### Scenario: Unrecognised category

- **WHEN** a template contains `${other.thing.value}`
- **THEN** the text is returned unchanged

### Requirement: Resource log messages

The engine SHALL write a resource's or interceptor's `log` message at INFO level when it handles a request, after replacing its placeholders.

#### Scenario: Log message with a placeholder

- **WHEN** a resource sets `log: "Fetched ${context.request.pathParams.id}"` and handles a request for `/users/7`
- **THEN** `Fetched 7` is logged
