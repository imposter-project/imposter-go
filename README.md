# imposter-go [![CI](https://github.com/imposter-project/imposter-go/actions/workflows/ci.yml/badge.svg)](https://github.com/imposter-project/imposter-go/actions/workflows/ci.yml)

A Go implementation of the [Imposter Mock Engine](https://www.imposter.sh). This project is the latest stable release of Imposter.

## Features

- 💻 Run locally: Lightweight local HTTP mock server
- 🚀 Run in AWS Lambda: low latency, high throughput, <140ms cold start (see [test results](./examples/lambda/perf-tests))
- 🐳 Run in Docker/Kubernetes or other container environments (13MB image size)
- ✅ [REST/HTTP API mock](https://docs.imposter.sh/rest_plugin/) support
- ✅ [SOAP/WSDL mock](https://docs.imposter.sh/soap_plugin/) support
- ✅ [OpenAPI/Swagger mock](https://docs.imposter.sh/openapi_plugin/) support
- ✅ [gRPC/Protobuf mock](https://docs.imposter.sh/grpc_plugin/) support (see [examples/grpc](./examples/grpc))
- ✅ [WebSocket mock](https://docs.imposter.sh/websocket_plugin/) support, including streamed and periodic server-initiated messages (see [examples/websocket/echo](./examples/websocket/echo)
- ✅ [Scheduled tasks](https://docs.imposter.sh/scheduled_tasks/) for periodic or cron-driven actions, such as webhook-style HTTP pushes (see [examples/rest/schedules](./examples/rest/schedules))
- ✅ JavaScript [scripting](https://docs.imposter.sh/scripting/)
- ✅ Support for [steps](https://docs.imposter.sh/steps/)
- ✅ Support for [simulated delays](https://docs.imposter.sh/performance_simulation/), [simulated errors](https://docs.imposter.sh/failure_simulation/) and [rate limiting](./docs/rate_limiting.md)
- ✅ Support for [passthrough/proxy to upstream services](./docs/passthrough.md)

## Limitations

- No support for Groovy scripting - migrate to JavaScript (ES6+)
- Legacy configuration format is supported, via a runtime flag (see below)

## Getting Started

The recommended way to get started for most users is to use the latest [Imposter CLI](https://github.com/imposter-project/imposter-cli).

> **Note**
> If you don't have Imposter CLI installed, or you want to use the `imposter-go` binary directly, continue to the [Installation](#Installation) section.

With Imposter CLI installed, use the `-t native` option, and pass `-v <version>`:

```
imposter up -t native -v <version>
```

...where `version` is from the [Releases](https://github.com/imposter-project/imposter-go/releases/) page, for example:

```
imposter up -t native -v 0.15.0
```

## Installation

### Using Pre-built Binaries

Download the latest release for your platform from GitHub:

#### macOS

```bash
# For Intel Macs (amd64)
curl -L https://github.com/imposter-project/imposter-go/releases/latest/download/imposter-go_darwin_amd64.tar.gz | tar xz
sudo mv imposter-go /usr/local/bin/

# For Apple Silicon Macs (arm64)
curl -L https://github.com/imposter-project/imposter-go/releases/latest/download/imposter-go_darwin_arm64.tar.gz | tar xz
sudo mv imposter-go /usr/local/bin/
```

#### Linux

```bash
# For amd64 systems
curl -L https://github.com/imposter-project/imposter-go/releases/latest/download/imposter-go_linux_amd64.tar.gz | tar xz
sudo mv imposter-go /usr/local/bin/

# For arm64 systems
curl -L https://github.com/imposter-project/imposter-go/releases/latest/download/imposter-go_linux_arm64.tar.gz | tar xz
sudo mv imposter-go /usr/local/bin/
```

#### Windows

1. Download the latest release from [GitHub Releases](https://github.com/imposter-project/imposter-go/releases/latest)
2. Extract the `imposter-go_windows_amd64.zip` file
3. Add the extracted `imposter-go.exe` to your PATH or move it to a directory in your PATH

### Using Docker

Docker images are available on [Docker Hub](https://hub.docker.com/r/outofcoffee/imposter).

There are two image variants:

| Variant | Image | Description |
|---------|-------|-------------|
| Core | `outofcoffee/imposter` | Minimal image with core functionality |
| All | `outofcoffee/imposter-all` | Includes all plugins |

Each image is published with the following tags:

- `5-beta` - latest beta release (major version)
- `<version>-beta` - specific version, e.g. `5.14.3-beta`

#### Quick start

```bash
docker run --rm -p 8080:8080 \
  -v /path/to/config:/opt/imposter/config \
  outofcoffee/imposter:5-beta
```

#### Pin to a specific version

```bash
docker run --rm -p 8080:8080 \
  -v /path/to/config:/opt/imposter/config \
  outofcoffee/imposter:5.14.3-beta
```

To use the all-in-one image (with all plugins):

```bash
docker run --rm -p 8080:8080 \
  -v /path/to/config:/opt/imposter/config \
  outofcoffee/imposter-all:5-beta
```

## Usage

Run with a directory containing Imposter configuration file(s):

```bash
imposter-go ./examples/rest/simple
```

Visit `http://localhost:8080/hello` in your browser or use `curl`:

```bash
curl http://localhost:8080/hello
```

#### Examples

The repository includes several examples demonstrating different features:

- [Simple REST API](examples/rest/simple) - Basic REST API mocking
- [SOAP Web Service](examples/soap/simple) - SOAP/WSDL-based service mocking
- [SOAP request validation](examples/soap/validation-example) - Opt-in WSDL/XSD request validation
- [OpenAPI HTTP API](examples/openapi/v30) - OpenAPI-based service mocking
- [Security](examples/rest/security) - Turn away requests without the right credentials
- [gRPC/Protobuf API](examples/grpc/simple) - gRPC/Protobuf API mocking
- [AWS Lambda](examples/lambda) - Running Imposter in AWS Lambda

---

## Configuration

A subset of the Imposter [environment variables](https://docs.imposter.sh/environment_variables/) are supported. For example:

Set the `IMPOSTER_PORT` environment variable to change the default port:
```bash
export IMPOSTER_PORT=9090  # Default: 8080
```

Enable recursive directory scanning for configuration files:
```bash
export IMPOSTER_CONFIG_SCAN_RECURSIVE=true  # Default: false
```

Set the `IMPOSTER_SERVER_URL` environment variable to override the URL reported by the server:
```bash
export IMPOSTER_SERVER_URL=http://example.com  # Default: http://localhost:8080
```

Set the `IMPOSTER_LOG_LEVEL` environment variable to control logging verbosity:
```bash
export IMPOSTER_LOG_LEVEL=DEBUG  # Available levels: TRACE, DEBUG, INFO, WARN, ERROR
```

The default log level is DEBUG. Available log levels:
- TRACE - Most verbose, logs all messages
- DEBUG - Detailed information for debugging
- INFO - General operational messages
- WARN - Warning messages for potentially harmful situations
- ERROR - Error messages for serious problems

### TLS and HTTP/2

By default Imposter serves HTTP/2. Without TLS the server runs with `h2c` (HTTP/2 cleartext), which also remains compatible with HTTP/1.1 clients.

To enable TLS (`h2` — HTTP/2 over TLS), set both of:

```bash
export IMPOSTER_TLS_CERT_FILE=/path/to/server.crt
export IMPOSTER_TLS_KEY_FILE=/path/to/server.key
```

Both variables must be set; setting only one is ignored with a warning. When TLS is enabled, the default `IMPOSTER_SERVER_URL` scheme becomes `https`.

HTTP/2 can be disabled (serving HTTP/1.1 only) by setting `IMPOSTER_HTTP2_ENABLED=false`. This applies to both cleartext and TLS modes.

### Legacy Configuration Support

Imposter Go supports legacy configuration formats, for backwards compatibility with older Imposter configurations.

Enable support for legacy configuration format:
```bash
export IMPOSTER_SUPPORT_LEGACY_CONFIG=true
```

When legacy configuration support is enabled, older configuration formats are automatically transformed. For example:

```yaml
# Legacy format (root-level fields)
plugin: rest
path: /hello
contentType: text/plain
response:
  staticData: Hello, World!
```

```yaml
# Legacy format (deprecated names for resource-level fields)
plugin: rest
resources:
  - path: /hello
    contentType: application/json
    response:
      staticFile: response.json # Deprecated, use file instead
      staticData: Hello, World! # Deprecated, use content instead
      scriptFile: transform.js  # Deprecated, use a script step instead
```

---

## Development

See the [Development Guide](docs/development.md) for instructions on building, testing, and contributing to the project.

---

## Licence

Imposter is licensed under the [Apache License 2.0](LICENSE) with the [Commons Clause](https://commonsclause.com/) License Condition v1.0. You may use, modify and redistribute it, and build products on top of it, but you may not sell the software itself, including as a paid hosted service or paid support, where the value comes entirely or substantially from Imposter's functionality. See [LICENSE](LICENSE) for the full terms.
