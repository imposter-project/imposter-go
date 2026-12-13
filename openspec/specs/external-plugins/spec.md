# external-plugins Specification

## Purpose

Defines how separately built plugins are found, started and given requests to process.

## Requirements

### Requirement: Opt-in loading

The engine SHALL look for external plugins only when `IMPOSTER_EXTERNAL_PLUGINS` is `true`.

#### Scenario: Not enabled

- **WHEN** the variable is unset
- **THEN** the plugin directory is not read

### Requirement: Plugin directory

The engine SHALL look for plugins in `IMPOSTER_PLUGIN_DIR`. When it is unset, the engine SHALL use `~/.imposter/plugins`, or the `plugins` directory of the deployment package in Lambda. It SHALL fail to start when plugins are enabled and the directory cannot be read.

#### Scenario: Plugins bundled for Lambda

- **WHEN** external plugins are enabled in Lambda and `IMPOSTER_PLUGIN_DIR` is unset
- **THEN** plugins are loaded from the deployment package's `plugins` directory

### Requirement: Plugin file names

The engine SHALL treat files named `plugin-NAME`, or `plugin-NAME.exe`, as the plugin `NAME`. It SHALL look in the plugin directory and in a subdirectory named after the engine's version, but not in other subdirectories.

#### Scenario: Plugin for this version

- **WHEN** the engine version is 5.22.0 and the directory contains `5.22.0/plugin-grpc`
- **THEN** the plugin `grpc` is found

### Requirement: Plugins started when used

The engine SHALL start only those external plugins named by the `plugin` field of a loaded configuration. It SHALL fail to start when one of them cannot be started or configured.

#### Scenario: Unused plugin

- **WHEN** the plugin directory contains `plugin-swaggerui` and no configuration names `swaggerui`
- **THEN** that plugin is not started

### Requirement: Plugin configuration

The engine SHALL give each started plugin the server URL and, for every loaded configuration, its directory, plugin name, specification file, WSDL file and `config` section.

#### Scenario: Specification used by another plugin

- **WHEN** an `openapi` configuration and a `swaggerui` configuration are loaded
- **THEN** the `swaggerui` plugin receives the `openapi` configuration's specification file

### Requirement: Request processing

A plugin SHALL be able to skip a request, or to change its body and headers before it is matched against the plugin's configured resources. The plugin SHALL then be able to change the response.

#### Scenario: Request skipped

- **WHEN** a plugin skips a request
- **THEN** the plugin's resources are not matched
- **AND** the request remains available to other plugins

### Requirement: Responses without a matching resource

When no configured resource handles a request that a plugin has not skipped, the plugin SHALL be able to supply the response itself.

#### Scenario: Plugin supplies the response

- **WHEN** no resource matches and the plugin returns a status code
- **THEN** the plugin's response is sent to the client
