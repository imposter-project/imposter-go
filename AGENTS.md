# AGENTS.md

This file provides guidance to agents when working with code in this repository.

## Conventions

- Use British English spelling for all function and variable names, comments and documentation.

## Related Repositories

Other repositories in the `imposter-project` GitHub organisation give useful context:

- [`imposter-project/imposter`](https://github.com/imposter-project/imposter) - User-facing documentation for the whole Imposter project, published at [docs.imposter.sh](https://docs.imposter.sh/), plus examples. It is the source of truth for user documentation: put new user docs there and link to them from here rather than duplicating them. Maintainer- and developer-facing material stays in this repository.
- [`imposter-project/imposter-cli`](https://github.com/imposter-project/imposter-cli) - The `imposter` command line tool. Users usually run this engine through it, for example `imposter up -t native [CONFIG_DIR]`, which downloads an `imposter-go` release. Its flags (such as `-d`/`--detach` on `imposter up`) are not flags of this repository's server binary, which takes config directories as positional arguments. README commands starting with `imposter` refer to the CLI.
- [`imposter-project/imposter-jvm-engine`](https://github.com/imposter-project/imposter-jvm-engine) - The previous engine (v4), written in Kotlin. Useful as a reference for the intended behaviour of shared configuration features.

## Specifications (OpenSpec)

`openspec/specs/` describes how Imposter currently behaves, with one spec per capability. Read the relevant spec before changing a capability.

- OpenSpec must be used for any change that would affect a spec or change existing behaviour, including features, bug fixes, API changes and configuration changes.
- Start with the `openspec-propose` skill, implement with `openspec-apply-change`, and finish with `openspec-archive-change`.
- Specs and change archives must be kept in sync. Before merging a change, archive the approved OpenSpec change so the specifications under `openspec/specs/` are updated.
- Run `npm ci` once to install the OpenSpec CLI, then check the specs with `npx openspec validate --all --strict`.

## Development Commands

### Building and Running
- `make build` - Build the binary with proper version information
- `make run <config-path>` - Compile and run the server with a configuration directory (development mode)
- `make install` - Install the binary to your Go bin directory
- `make fmt` - Format all Go code
- `make build-plugins` - Build external plugins (currently swaggerui)

### Testing
- `make test` - Run all tests
- `make coverage` - Run tests with coverage report
- `make coverage-html` - Generate HTML coverage report in coverage.html
- `go test ./path/to/package` - Run tests for a specific package
- `go test -v ./path/to/package` - Run tests with verbose output

### Common Development Workflow
```bash
# Run the server with an example config during development
make run ./examples/rest/simple

# Test your changes
make test

# Format code before committing
make fmt
```

## Architecture Overview

Imposter-go is a mock server engine that supports REST, SOAP, OpenAPI, gRPC and websockets mocking with a plugin-based architecture.

### Core Components

**Adapter Layer** (`internal/adapter/`):
- Supports multiple runtime modes: HTTP server and AWS Lambda
- `httpserver/` - Standard HTTP server implementation
- `awslambda/` - AWS Lambda runtime adapter
- Mode detection happens automatically at startup

**Plugin System** (`plugin/`):
- Plugin interface defines `HandleRequest()` for processing HTTP requests
- Built-in plugins: `rest/`, `openapi/`, `soap/`
- External plugins supported via `external/` directory using Go plugins
- Each plugin handles specific mock types and configuration formats

**Configuration System** (`internal/config/`):
- YAML-based configuration with support for legacy formats
- `model.go` defines the configuration structure
- `legacy.go` handles backward compatibility transformations
- Supports recursive directory scanning for config files

**Request Processing Flow**:
1. Request enters via adapter (HTTP server or Lambda)
2. Config loader discovers and parses YAML configuration files
3. Plugin loader instantiates appropriate plugins based on config
4. Request routed to matching plugin via `HandleRequest()`
5. Plugin processes request using matchers, scripts, and response processors
6. Response returned through adapter

**Key Internal Packages**:
- `internal/handler/` - HTTP request routing and CORS handling
- `internal/matcher/` - Request matching logic (path, headers, body)
- `internal/response/` - Response processing and templating
- `internal/steps/` - Multi-step request processing with scripting support
- `internal/store/` - Data persistence (in-memory, Redis, DynamoDB)
- `internal/template/` - Response templating engine

### Configuration Format

Imposter uses YAML configuration files with this structure:
- `plugin` - Specifies the plugin type (rest, openapi, soap)
- `resources` - Array of mock resource definitions with paths, methods, responses
- Support for scripting (JavaScript), templating, conditional responses
- Legacy format support can be enabled via `IMPOSTER_SUPPORT_LEGACY_CONFIG=true`

### Testing Strategy

- Integration tests in `test/integration_test.go` create temporary configs and test full request flow
- Unit tests throughout codebase test individual components
- Test utilities in `test/testutils/` provide helper functions
- Examples in `examples/` serve as both documentation and integration test cases

