# Spec Delta

## MODIFIED Requirements

### Requirement: Combined configuration files

The engine SHALL combine all `websocket` configurations with absent or identical root `security` policies so that a connection can use the resources, interceptors and stores from every file. It SHALL refuse to start rather than combine configurations whose root `security` policies differ.

#### Scenario: Resources in two files

- **WHEN** two files define resources for the same path and different messages
- **THEN** one connection receives replies from both

#### Scenario: Public file before private file

- **WHEN** a file without root `security` loads before a file whose root `security` sets `default: Deny`
- **THEN** startup fails with an error explaining that the WebSocket root security policies differ

#### Scenario: Private file before public file

- **WHEN** a file whose root `security` sets `default: Deny` loads before a file without root `security`
- **THEN** startup fails with an error explaining that the WebSocket root security policies differ

#### Scenario: Public document before private document

- **WHEN** a YAML document without root `security` precedes a WebSocket document whose root `security` sets `default: Deny` in the same file
- **THEN** startup fails with an error explaining that the WebSocket root security policies differ

#### Scenario: Private document before public document

- **WHEN** a WebSocket document whose root `security` sets `default: Deny` precedes a YAML document without root `security` in the same file
- **THEN** startup fails with an error explaining that the WebSocket root security policies differ

#### Scenario: Identical root security policies

- **WHEN** two WebSocket files contain identical root `security` policies
- **THEN** their resources are combined and the shared policy applies to every resource
