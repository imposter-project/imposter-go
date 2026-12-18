# Spec Delta

## ADDED Requirements

### Requirement: Directory response file access restriction

The engine SHALL NOT serve a directory response file located outside the configured `dir`, even when that file remains inside the configuration directory.

#### Scenario: Encoded parent segment selects a sibling file

- **WHEN** a resource path is `/public/*` with `dir: public` and the request path contains an encoded parent segment that resolves to `imposter-config.yaml` beside `public`
- **THEN** the response status is 500
- **AND** the contents of `imposter-config.yaml` are not returned

#### Scenario: File remains within the configured directory

- **WHEN** a resource path is `/public/*` with `dir: public` and the request path is `/public/css/main.css`
- **THEN** the response is the contents of `public/css/main.css`
