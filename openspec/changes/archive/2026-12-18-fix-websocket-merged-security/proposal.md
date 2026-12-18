# Proposal

## Why

Combining WebSocket configuration files into one configuration can discard a later root `security` policy or apply the first file's policy to resources from every file. A public file loaded before a private file with `default: Deny` can therefore expose private WebSocket resources without credentials.

## What Changes

- Preserve the existing combination of WebSocket files when their root security policies are absent or identical.
- Refuse to start when WebSocket files with different root security policies would be combined, because one merged configuration cannot preserve each file's policy.
- Add regression coverage for separate files and multiple YAML documents, with public and private configurations in both orders.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `websocket-mocking`: Define how root security policies affect the combination of WebSocket configuration files and documents.

## Impact

- Configuration loading returns an error for unsafe WebSocket combinations instead of starting with dropped or over-applied root security.
- Existing WebSocket configurations without root security, or with identical root security policies, continue to combine as before.
- Changes are limited to the configuration loader, its unit and loading tests, and the WebSocket mocking specification.
