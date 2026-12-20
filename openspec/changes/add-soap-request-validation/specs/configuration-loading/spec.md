# Spec Delta

## MODIFIED Requirements

### Requirement: Startup validation
The engine SHALL refuse to start when a configuration names an unknown plugin or contains settings that its plugin does not support. It SHALL accept configuration that is valid for the selected plugin, including omitting `specFile` for plugins other than `openapi`.

#### Scenario: WebSocket setting on another plugin

- **WHEN** a `rest` resource declares `on`, `responses` or `schedule`
- **THEN** startup fails with an error identifying the resource path

#### Scenario: Unknown plugin

- **WHEN** a configuration sets `plugin` to a name that is neither built in nor a loaded external plugin
- **THEN** startup fails with a plugin-not-found error

#### Scenario: Non-OpenAPI plugin without specFile

- **WHEN** a `rest` configuration omits `specFile`
- **THEN** startup succeeds

#### Scenario: OpenAPI configuration without specFile

- **WHEN** an `openapi` configuration omits `specFile`
- **THEN** startup fails with an error identifying the missing specification file
