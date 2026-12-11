# Environment Variables

This document lists all environment variables that Imposter supports, their purposes, default values, and examples.

## Core Configuration

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_PORT` | HTTP server port | `"8080"` | `IMPOSTER_PORT=3000` |
| `IMPOSTER_SERVER_URL` | Server base URL | `http://localhost:{PORT}` | `IMPOSTER_SERVER_URL=https://api.example.com` |
| `IMPOSTER_CONFIG_DIR` | Configuration directory path, or several separated by commas. Used when no directory is given as a command-line argument | None; startup fails if no directory is given (on AWS Lambda: `/var/task/config`) | `IMPOSTER_CONFIG_DIR=/app/config` |
| `IMPOSTER_CONFIG_SCAN_RECURSIVE` | Enable recursive config scanning | `false` | `IMPOSTER_CONFIG_SCAN_RECURSIVE=true` |
| `IMPOSTER_AUTO_BASE_PATH` | Auto-generate base paths from directory structure | `false` | `IMPOSTER_AUTO_BASE_PATH=true` |
| `IMPOSTER_SUPPORT_LEGACY_CONFIG` | Enable legacy configuration format support | `false` | `IMPOSTER_SUPPORT_LEGACY_CONFIG=true` |

## TLS and HTTP/2

By default Imposter serves HTTP/2. When TLS is configured, the server uses `h2` (HTTP/2 over TLS); otherwise it uses `h2c` (HTTP/2 cleartext), which also remains compatible with HTTP/1.1 clients. HTTP/2 can be disabled via `IMPOSTER_HTTP2_ENABLED=false` to serve HTTP/1.1 only (applies to both cleartext and TLS modes). Both `IMPOSTER_TLS_CERT_FILE` and `IMPOSTER_TLS_KEY_FILE` must be set together to enable TLS; setting only one is ignored with a warning.

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_TLS_CERT_FILE` | Path to the PEM-encoded TLS certificate file | Not set (TLS disabled) | `IMPOSTER_TLS_CERT_FILE=/etc/imposter/tls/server.crt` |
| `IMPOSTER_TLS_KEY_FILE` | Path to the PEM-encoded TLS private key file | Not set (TLS disabled) | `IMPOSTER_TLS_KEY_FILE=/etc/imposter/tls/server.key` |
| `IMPOSTER_HTTP2_ENABLED` | Enable HTTP/2 (h2/h2c). Set to `false` to serve HTTP/1.1 only | `true` | `IMPOSTER_HTTP2_ENABLED=false` |

When TLS is enabled, the default `IMPOSTER_SERVER_URL` scheme becomes `https`, and port `443` is omitted from the generated URL.

## Plugin System

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_EXTERNAL_PLUGINS` | Enable external plugin support | `false` | `IMPOSTER_EXTERNAL_PLUGINS=true` |
| `IMPOSTER_PLUGIN_DIR` | Directory containing external plugins | `~/.imposter/plugins` (on AWS Lambda: `<package dir>/plugins`) | `IMPOSTER_PLUGIN_DIR=/app/plugins` |

> External plugins are strictly opt-in: nothing is read from disk unless `IMPOSTER_EXTERNAL_PLUGINS=true`. This is deliberate, as it avoids any filesystem work during startup, which is most noticeable on AWS Lambda cold starts.
>
> On AWS Lambda, set `IMPOSTER_EXTERNAL_PLUGINS=true` on the function to load plugins bundled in the deployment package's `plugins` directory, which is the default plugin location there.

## Logging

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_LOG_LEVEL` | Logging level | `"DEBUG"` | `IMPOSTER_LOG_LEVEL=INFO` |

## Store Configuration

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_STORE_DRIVER` | Store backend driver | In-memory | `IMPOSTER_STORE_DRIVER=store-dynamodb` |
| `IMPOSTER_STORE_KEY_PREFIX` | Prefix for all store keys | No prefix | `IMPOSTER_STORE_KEY_PREFIX=imposter:` |

## DynamoDB Store

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_STORE_DYNAMODB_REGION` | AWS region for DynamoDB | `AWS_REGION` value | `IMPOSTER_STORE_DYNAMODB_REGION=us-west-2` |
| `IMPOSTER_STORE_DYNAMODB_TABLE` | DynamoDB table name | No default (required) | `IMPOSTER_STORE_DYNAMODB_TABLE=imposter-data` |
| `IMPOSTER_STORE_DYNAMODB_TTL` | TTL for DynamoDB items (seconds) | No TTL (-1) | `IMPOSTER_STORE_DYNAMODB_TTL=3600` |
| `IMPOSTER_STORE_DYNAMODB_TTL_ATTRIBUTE` | DynamoDB TTL attribute name | `"ttl"` | `IMPOSTER_STORE_DYNAMODB_TTL_ATTRIBUTE=expires_at` |

## Redis Store

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `REDIS_ADDR` | Redis server address | `"localhost:6379"` | `REDIS_ADDR=redis.example.com:6379` |
| `REDIS_PASSWORD` | Redis authentication password | No password | `REDIS_PASSWORD=secretpassword` |
| `IMPOSTER_STORE_REDIS_EXPIRY` | Redis key expiration duration | No expiration (-1) | `IMPOSTER_STORE_REDIS_EXPIRY=30m` |

## Rate Limiter

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_RATE_LIMITER_TTL` | Rate limiter data TTL (seconds) | `300` (5 minutes) | `IMPOSTER_RATE_LIMITER_TTL=600` |

## Passthrough / Upstream Proxy

See [passthrough.md](./passthrough.md) for details on the feature.

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_PASSTHROUGH_TIMEOUT` | Timeout for requests forwarded to an upstream (Go duration syntax) | `30s` | `IMPOSTER_PASSTHROUGH_TIMEOUT=5s` |
| `IMPOSTER_PASSTHROUGH_FORWARDED_HEADERS` | Inject `X-Forwarded-For`, `X-Forwarded-Host`, `X-Forwarded-Proto` and `Via` headers into forwarded requests | `false` | `IMPOSTER_PASSTHROUGH_FORWARDED_HEADERS=true` |

## OpenAPI

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR` | Default validation behaviour when not explicitly configured (applies to OpenAPI requests/responses and SOAP requests) | `ignore` unless overridden by the environment variable | `IMPOSTER_OPENAPI_VALIDATION_DEFAULT_BEHAVIOUR=fail` |
| `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` | Allow OpenAPI `$ref` to resolve local file references. Downloaded specifications require explicit opt-in. | `true` for local specifications; opt-in for downloaded specifications | `IMPOSTER_OPENAPI_ALLOW_FILE_REFS=true` |
| `IMPOSTER_OPENAPI_ALLOW_REMOTE_REFS` | Allow OpenAPI `$ref` to resolve remote (http/https) references. | `false` | `IMPOSTER_OPENAPI_ALLOW_REMOTE_REFS=true` |

Local specifications resolve file references relative to the specification file. Downloaded specifications disable file references unless this variable is explicitly `true`. When enabled, only relative references within the configuration directory are resolved; absolute paths, paths outside that directory and symbolic links that escape it are rejected.

## AWS Integration

| Variable | Purpose | Default Value | Example |
|----------|---------|---------------|---------|
| `AWS_LAMBDA_FUNCTION_NAME` | AWS Lambda function name (auto-detected) | Not set | `AWS_LAMBDA_FUNCTION_NAME=my-function` |
| `AWS_REGION` | AWS region for SDK operations | Not set | `AWS_REGION=eu-west-1` |
| `AWS_ACCESS_KEY_ID` | AWS access key ID | Not set | `AWS_ACCESS_KEY_ID=AKIAIOSFODNN7EXAMPLE` |
| `AWS_SECRET_ACCESS_KEY` | AWS secret access key | Not set | `AWS_SECRET_ACCESS_KEY=wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY` |
| `AWS_DEFAULT_REGION` | AWS default region | Not set | `AWS_DEFAULT_REGION=us-east-1` |
| `AWS_ENDPOINT_URL` | Custom AWS endpoint URL | Not set | `AWS_ENDPOINT_URL=http://localhost:4566` |

## Template Variable Substitution

Imposter supports environment variable substitution in configuration files using the `${env.VARIABLE_NAME}` syntax:

```yaml
# In configuration files
server:
  port: ${env.PORT:-8080}
  host: ${env.HOST:-localhost}
database:
  url: ${env.DATABASE_URL}
```

| Syntax | Purpose | Example |
|--------|---------|---------|
| `${env.VAR_NAME}` | Substitute environment variable | `${env.DATABASE_URL}` |
| `${env.VAR_NAME:-default}` | Substitute with default if not set | `${env.PORT:-8080}` |

## Config-level Variables

For values that are shared across a configuration file but don't need to come
from the environment, define a top-level `vars` section and reference entries
using the `${var.NAME}` syntax. Variables are resolved at config parse time and
work in any string-valued field (paths, response content/file, headers, etc.)
across all plugins.

```yaml
plugin: rest
vars:
  api_base_path: /api/v2
  default_host: example.com

resources:
  - path: ${var.api_base_path}/users
    response:
      content: '{"host": "${var.default_host}"}'

  - path: ${var.api_base_path}/items
    response:
      content: '{"host": "${var.default_host}"}'
```

| Syntax | Purpose | Example |
|--------|---------|---------|
| `${var.NAME}` | Substitute config-level variable | `${var.api_base_path}` |
| `${var.NAME:-default}` | Substitute with default if not defined | `${var.region:-us-east-1}` |

Environment variables are substituted before config variables, so a variable
value may itself contain an `${env.VAR_NAME}` reference. Undefined variable
references without a default are left intact and a warning is logged at startup.

## Usage Examples

### Basic Setup
```bash
export IMPOSTER_PORT=3000
export IMPOSTER_CONFIG_DIR=/app/configs
export IMPOSTER_LOG_LEVEL=INFO
imposter
```

### DynamoDB Backend
```bash
export IMPOSTER_STORE_DRIVER=store-dynamodb
export IMPOSTER_STORE_DYNAMODB_REGION=us-west-2
export IMPOSTER_STORE_DYNAMODB_TABLE=imposter-data
export IMPOSTER_STORE_DYNAMODB_TTL=3600
imposter
```

### Redis Backend
```bash
export IMPOSTER_STORE_DRIVER=store-redis
export REDIS_ADDR=redis.example.com:6379
export REDIS_PASSWORD=mypassword
export IMPOSTER_STORE_REDIS_EXPIRY=1h
imposter
```

### AWS Lambda Deployment
```bash
export AWS_REGION=eu-west-1
export IMPOSTER_CONFIG_DIR=/var/task/config
export IMPOSTER_STORE_DRIVER=store-dynamodb
export IMPOSTER_STORE_DYNAMODB_TABLE=imposter-lambda-data
export IMPOSTER_STORE_DYNAMODB_TTL=300
```

### TLS (h2)
```bash
export IMPOSTER_TLS_CERT_FILE=/etc/imposter/tls/server.crt
export IMPOSTER_TLS_KEY_FILE=/etc/imposter/tls/server.key
imposter
```

### External Plugins
```bash
export IMPOSTER_EXTERNAL_PLUGINS=true
export IMPOSTER_PLUGIN_DIR=/app/plugins
export IMPOSTER_CONFIG_DIR=/app/config
imposter
```
