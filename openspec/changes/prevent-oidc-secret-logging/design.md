# Design

## Context

`OIDCServer.Configure` currently sends `LightweightConfig.PluginConfig` to `Trace` after loading it. The byte slice can be rendered as decimal bytes or base64 by different logging formats, and the host bridge forwards the entry to the main logging pipeline. The adjacent info entry already records user and client counts without configuration values.

## Goals / Non-Goals

**Goals:**

- Ensure configuration performed through `OIDCServer.Configure` emits no raw or reversibly encoded credentials or key material, including at TRACE level.
- Exercise the public configuration entry point with both HMAC and RSA configurations.

**Non-Goals:**

- Add generic redaction to the host bridge or change logging in other plugins.
- Change OIDC configuration parsing, validation, endpoints or token signing.

## Decisions

- Delete the raw configuration TRACE entry rather than redacting it. The existing info entry retains useful user and client counts, while removal avoids maintaining a redaction scheme for nested and future configuration fields.
- Capture TRACE output in regression tests through `Configure`. Assert that simple sensitive values, the RSA private key and base64-encoded raw configuration are absent; this covers both direct string logging and byte-slice serialisation.
- Use distinct test credentials and a generated RSA key pair so a failure identifies the configuration path that leaked.

## Risks / Trade-offs

- [Raw configuration diagnostics are no longer available] → Retain the existing non-sensitive user and client counts.
- [A future log entry could reintroduce sensitive values] → Keep regression coverage at the public configuration entry point for HMAC and RSA configurations, including encoded raw configuration.

## Migration Plan

No configuration or data migration is required. Deploy the updated plugin with the normal plugin release process.
