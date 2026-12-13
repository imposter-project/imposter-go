# Spec Delta

## MODIFIED Requirements

### Requirement: Default response selection

For an operation, with or without response content, the plugin SHALL by default use the lowest declared status code that is 200 or above. It SHALL treat the specification's `default` response as status 200 unless a 200 response is declared.

#### Scenario: Created response

- **WHEN** an operation declares 201 and 404 responses that have content
- **THEN** the default response status is 201

#### Scenario: Response without content

- **WHEN** an OpenAPI 3 operation declares only a 204 response, without `content`
- **THEN** the response status is 204

## ADDED Requirements

### Requirement: Responses without content

When the selected response in the specification declares no content, the plugin SHALL return an empty body, for both OpenAPI 3 and Swagger 2.0 specifications.

#### Scenario: Accepted without content

- **WHEN** an operation declares only a 202 response, without content or a schema
- **THEN** the response status is 202
- **AND** the response body is empty
