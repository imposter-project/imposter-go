# Spec Delta

## MODIFIED Requirements

### Requirement: References to other files

The plugin SHALL resolve `$ref` references to local files for specifications loaded from local paths unless `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is `false`. For URL-backed specifications, it SHALL resolve local file references only when that variable is explicitly `true`, and SHALL confine them to relative paths within the configuration directory. It SHALL resolve remote references only when `IMPOSTER_OPENAPI_ALLOW_REMOTE_REFS` is `true` or `config.externalBaseURL` is set.

#### Scenario: Local file reference

- **WHEN** a specification loaded from a local path refers to a schema in a file next to it and the variables are unset
- **THEN** the schema is resolved relative to the specification file

#### Scenario: Local file reference disabled

- **WHEN** a specification loaded from a local path refers to another local file and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is `false`
- **THEN** the file reference is not resolved

#### Scenario: Downloaded file reference disabled by default

- **WHEN** a URL-backed specification refers to a local file and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is unset
- **THEN** the file reference is not resolved and the file contents are not exposed in a response

#### Scenario: Downloaded file reference explicitly enabled

- **WHEN** a URL-backed specification refers to a schema in the configuration directory and `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is explicitly `true`
- **THEN** the schema is resolved relative to the configuration directory

#### Scenario: Absolute downloaded file reference rejected

- **WHEN** a URL-backed specification uses an absolute local file reference, including when file references are explicitly enabled
- **THEN** the reference is rejected and the file contents are not exposed

#### Scenario: Traversing downloaded file reference rejected

- **WHEN** a URL-backed specification uses a relative reference that escapes the configuration directory and file references are explicitly enabled
- **THEN** the reference is rejected and the file contents are not exposed

#### Scenario: Symbolic link escape rejected

- **WHEN** a URL-backed specification refers to a symbolic link in the configuration directory that targets a file outside it and file references are explicitly enabled
- **THEN** the reference is rejected and the target contents are not exposed
