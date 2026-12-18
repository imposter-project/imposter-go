# Proposal

## Why

A downloaded OpenAPI specification is untrusted input, but it can currently use `$ref` to read recognised local YAML and JSON files. A Swagger 2 response example can copy a value from such a file into an HTTP response, disclosing local secrets.

## What Changes

- **BREAKING**: Disable local file references for URL-backed specifications unless `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` is explicitly set to `true`.
- When file references are explicitly enabled for a URL-backed specification, resolve only relative references confined to the configuration directory. Reject absolute paths, paths outside that directory and symbolic links that escape it.
- Preserve the existing default file-reference behaviour for specifications loaded from local paths.
- Add regression tests covering response exfiltration, absolute and traversing references, symbolic links and the explicit opt-in.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `openapi-mocking`: Change the reference-resolution requirements for URL-backed specifications and define the confined opt-in behaviour.

## Impact

- OpenAPI plugin specification loading and parser configuration.
- The `IMPOSTER_OPENAPI_ALLOW_FILE_REFS` environment variable becomes an explicit opt-in for URL-backed specifications; its default remains unchanged for local specifications.
- OpenAPI mocking specification and regression tests. No new dependency is required.
