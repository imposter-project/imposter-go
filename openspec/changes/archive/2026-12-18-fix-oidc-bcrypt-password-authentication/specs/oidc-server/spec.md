# Spec Delta

## MODIFIED Requirements

### Requirement: User login

When a user submits a valid username and password, the plugin SHALL redirect to the client's redirect URI with an authorisation code and the original `state`. Passwords SHALL be accepted in configuration as plain text or bcrypt hashes. A stored bcrypt hash SHALL only verify the original password and SHALL NOT be accepted as the password itself.

#### Scenario: Wrong password

- **WHEN** the user submits an incorrect password
- **THEN** the login form is shown again with an error message

#### Scenario: Plaintext password

- **WHEN** the user submits the plaintext password configured for their username
- **THEN** the plugin redirects to the client's redirect URI with an authorisation code and the original `state`

#### Scenario: Original password for a bcrypt hash

- **WHEN** the user submits the original password for the bcrypt hash configured for their username
- **THEN** the plugin redirects to the client's redirect URI with an authorisation code and the original `state`

#### Scenario: Stored bcrypt hash submitted as the password

- **WHEN** the user submits the complete bcrypt hash configured for their username instead of the original password
- **THEN** the login form is shown again with an error message and no authorisation code is issued
