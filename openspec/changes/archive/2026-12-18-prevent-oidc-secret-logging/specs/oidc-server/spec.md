# Spec Delta

## ADDED Requirements

### Requirement: Configuration logging

The plugin SHALL NOT write raw OIDC configuration, credentials, signing secrets or private keys to logs at any level, including reversible encodings of those values. Configuration summary logs SHALL be limited to non-sensitive metadata such as user and client counts.

#### Scenario: HMAC configuration at TRACE level

- **WHEN** the plugin is configured with a user password, client secret and HMAC secret while TRACE logging is enabled
- **THEN** the logs contain neither those values nor an encoded copy of the raw configuration
- **AND** the configuration summary contains only the user and client counts

#### Scenario: RSA configuration at TRACE level

- **WHEN** the plugin is configured with an RSA private key while TRACE logging is enabled
- **THEN** the logs contain neither the private key nor an encoded copy of the raw configuration
