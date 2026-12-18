# Proposal

## Why

Directory responses currently validate request-derived paths against the whole configuration directory rather than the configured response directory. An encoded parent segment can therefore read a sibling file within the configuration directory, including configuration, scripts or credentials.

## What Changes

- Restrict directory response files to the configured `dir`, including when the request contains encoded dot segments.
- Return status 500 without file contents when a directory response path escapes that directory.
- Preserve the existing configuration-directory restriction for ordinary response files and valid directory response behaviour.
- Add regression coverage for traversal to a sibling file inside the configuration directory.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `response-generation`: strengthen the directory response requirement so request-derived files must remain within the configured response directory.

## Impact

Affected code is the shared response processor and its tests. The change alters only rejection of unsafe directory response paths; configuration formats, APIs and dependencies are unchanged.
