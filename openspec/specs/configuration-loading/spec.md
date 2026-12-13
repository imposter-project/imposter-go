# configuration-loading Specification

## Purpose

Defines how Imposter finds, reads, combines and validates its configuration files before it starts serving requests.

## Requirements

### Requirement: Configuration directory selection

The engine SHALL load configuration from the directory given as the first command-line argument, or from `IMPOSTER_CONFIG_DIR` when no argument is given. The value SHALL accept several directories separated by commas.

#### Scenario: Directory given as an argument

- **WHEN** the engine is started with a directory argument and `IMPOSTER_CONFIG_DIR` is also set
- **THEN** configuration is loaded from the directory given as the argument

#### Scenario: Several directories

- **WHEN** the value is `/config/a,/config/b`
- **THEN** configuration files from both directories are loaded

#### Scenario: No directory given

- **WHEN** there is no argument and `IMPOSTER_CONFIG_DIR` is unset
- **THEN** startup fails with an error explaining how to provide the directory

### Requirement: Configuration file discovery

The engine SHALL load files whose names end in `-config.yaml`, `-config.yml` or `-config.json`. It SHALL fail to start when a specified directory is invalid or no configuration file is found.

#### Scenario: Matching file name

- **WHEN** the directory contains `orders-config.yaml` and `notes.yaml`
- **THEN** only `orders-config.yaml` is loaded as configuration

#### Scenario: Empty directory

- **WHEN** none of the specified directories contains a matching file
- **THEN** startup fails with an error stating that no configuration files were found

### Requirement: Recursive scanning

The engine SHALL scan subdirectories for configuration files only when `IMPOSTER_CONFIG_SCAN_RECURSIVE` is `true`.

#### Scenario: Scanning disabled by default

- **WHEN** a configuration file exists only in a subdirectory and the variable is unset
- **THEN** the file is not loaded

#### Scenario: Scanning enabled

- **WHEN** `IMPOSTER_CONFIG_SCAN_RECURSIVE=true` is set
- **THEN** configuration files in subdirectories are loaded

### Requirement: Ignored paths

The engine SHALL skip paths containing `.git`, `.idea`, `.svn` or `node_modules` while scanning. When the configuration directory contains an `.imposterignore` file, its entries SHALL replace these defaults; blank lines and lines starting with `#` SHALL be disregarded.

#### Scenario: Custom ignore file

- **WHEN** `.imposterignore` contains the line `drafts`
- **AND** recursive scanning is enabled
- **THEN** configuration files under `drafts` are not loaded

### Requirement: Multiple YAML documents

The engine SHALL load every YAML document in a configuration file as a separate configuration when legacy configuration support is disabled.

#### Scenario: Two documents in one file

- **WHEN** a file contains two documents separated by `---`
- **THEN** the resources of both documents are served

### Requirement: Base paths

The engine SHALL prefix the configured paths of resources and interceptors with the configuration's `basePath`. When `IMPOSTER_AUTO_BASE_PATH` is `true` and no `basePath` is set, the engine SHALL use the file's directory relative to the configuration directory as the base path.

#### Scenario: Explicit base path

- **WHEN** a configuration sets `basePath: /v1` and a resource path `/users`
- **THEN** the resource responds at `/v1/users`

#### Scenario: Interceptor without a path

- **WHEN** a configuration sets `basePath` and has an interceptor with no path
- **THEN** the interceptor is not restricted to the base path

#### Scenario: Automatic base path

- **WHEN** `IMPOSTER_AUTO_BASE_PATH=true` is set and the configuration file is in the `orders` subdirectory
- **THEN** its resource paths are prefixed with `/orders`

### Requirement: Relative file references

The engine SHALL resolve relative response files, response directories, script files, specification files, WSDL files and store preload files against the directory holding the configuration file that references them.

#### Scenario: File in a subdirectory

- **WHEN** `orders/api-config.yaml` refers to the response file `order.json`
- **THEN** the engine reads `orders/order.json`

### Requirement: Environment variable substitution

The engine SHALL replace `${env.NAME}` in configuration files with the value of the environment variable before parsing. `${env.NAME:-default}` SHALL use the default when the variable is unset. An unset variable without a default SHALL be replaced with an empty string.

#### Scenario: Default used

- **WHEN** a configuration contains `${env.HOST:-localhost}` and `HOST` is unset
- **THEN** the value is `localhost`

### Requirement: Configuration variable substitution

The engine SHALL replace `${var.NAME}` with the matching entry of the top-level `vars` section when the file is loaded, after environment variables are substituted. `${var.NAME:-default}` SHALL use the default when the entry is undefined.

#### Scenario: Variable containing an environment reference

- **WHEN** `vars` defines `host: ${env.HOST}` and a response contains `${var.host}`
- **THEN** the response contains the value of the `HOST` environment variable

#### Scenario: Undefined variable

- **WHEN** `${var.missing}` is used without a default and is not defined
- **THEN** the reference is left unchanged
- **AND** a warning is logged

### Requirement: Startup validation

The engine SHALL refuse to start when a configuration names an unknown plugin or contains settings that its plugin does not support.

#### Scenario: WebSocket setting on another plugin

- **WHEN** a `rest` resource declares `on`, `responses` or `schedule`
- **THEN** startup fails with an error identifying the resource path

#### Scenario: Unknown plugin

- **WHEN** a configuration sets `plugin` to a name that is neither built in nor a loaded external plugin
- **THEN** startup fails with a plugin-not-found error
