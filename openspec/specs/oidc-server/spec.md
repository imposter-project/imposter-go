# oidc-server Specification

## Purpose

Defines the OpenID Connect provider supplied by the `oidc-server` external plugin for testing applications that sign users in.

## Requirements

### Requirement: Configuration

The plugin SHALL read users and clients from its `config` section. Each user SHALL need a username and password, and each client an ID and at least one redirect URI. Without a `config` section the plugin SHALL use built-in test users and a test client.

#### Scenario: No clients

- **WHEN** the `config` section has users but no clients
- **THEN** startup fails

### Requirement: Configuration logging

The plugin SHALL NOT write raw OIDC configuration, credentials, signing secrets or private keys to logs at any level, including reversible encodings of those values. Configuration summary logs SHALL be limited to non-sensitive metadata such as user and client counts.

#### Scenario: HMAC configuration at TRACE level

- **WHEN** the plugin is configured with a user password, client secret and HMAC secret while TRACE logging is enabled
- **THEN** the logs contain neither those values nor an encoded copy of the raw configuration
- **AND** the configuration summary contains only the user and client counts

#### Scenario: RSA configuration at TRACE level

- **WHEN** the plugin is configured with an RSA private key while TRACE logging is enabled
- **THEN** the logs contain neither the private key nor an encoded copy of the raw configuration

### Requirement: Endpoint paths

The plugin SHALL serve its endpoints under `path_prefix`, which SHALL default to `/oidc`.

#### Scenario: Custom prefix

- **WHEN** `path_prefix: auth` is set
- **THEN** the authorisation endpoint is `/auth/authorize`

### Requirement: Discovery document

`GET PREFIX/.well-known/openid-configuration` SHALL return a JSON discovery document whose issuer is the server URL followed by the path prefix, and whose endpoint URLs use the same base.

#### Scenario: Discovery

- **WHEN** the server URL is `http://localhost:8080` and the default prefix is used
- **THEN** the issuer is `http://localhost:8080/oidc`

### Requirement: Authorisation request

`GET PREFIX/authorize` SHALL show a login form when the client and redirect URI are registered, the response type is `code` and the scope includes `openid`.

#### Scenario: Unregistered redirect URI

- **WHEN** the client is known but the redirect URI is not registered for it
- **THEN** an error page with status 400 is returned and the browser is not redirected

#### Scenario: Unsupported response type

- **WHEN** the response type is `token`
- **THEN** the browser is redirected with the error `unsupported_response_type`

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

### Requirement: Authorisation codes

An authorisation code SHALL be valid for 10 minutes, for one successful use, and only for the client and redirect URI it was issued for.

#### Scenario: Code used twice

- **WHEN** a client exchanges a code that has already been exchanged
- **THEN** the response has status 400 and the error `invalid_grant`

### Requirement: Token request

`POST PREFIX/token` SHALL exchange an authorisation code for a bearer access token valid for one hour and an ID token. When the client has a secret, it SHALL be supplied in the form data or by HTTP Basic authentication.

#### Scenario: Wrong client secret

- **WHEN** the supplied client secret is incorrect
- **THEN** the response has status 400 and the error `invalid_client`

### Requirement: PKCE

The plugin SHALL support the PKCE methods `S256` and `plain`. When the authorisation request has a code challenge, the token request SHALL include a matching code verifier.

#### Scenario: Missing verifier

- **WHEN** a code was issued with a code challenge and the token request has no `code_verifier`
- **THEN** the response has status 400 and the error `invalid_grant`

### Requirement: Token signing

The plugin SHALL sign ID tokens with RS256 by default, or HS256 when `jwt.algorithm` is `HS256`. It SHALL generate signing keys at startup when none are configured, and reject an HS256 secret shorter than 32 characters.

#### Scenario: Default signing

- **WHEN** no `jwt` settings are configured
- **THEN** ID tokens are signed with RS256 using a generated key

### Requirement: Signing keys endpoint

`GET PREFIX/.well-known/jwks.json` SHALL return the RS256 public key, or an empty key list when HS256 is used.

#### Scenario: Public key

- **WHEN** RS256 is used
- **THEN** the response contains a key whose `kid` matches the ID token header

### Requirement: User information

`PREFIX/userinfo` SHALL return the user's `sub` and the claims allowed by the token's scopes when given a valid bearer token, and SHALL return 401 otherwise.

#### Scenario: Email scope

- **WHEN** the token's scopes are `openid email` and the user has an `email` claim
- **THEN** the response contains `sub` and `email`

#### Scenario: Invalid token

- **WHEN** the bearer token is unknown or expired
- **THEN** the response status is 401

### Requirement: Logout

`PREFIX/logout` SHALL invalidate the access tokens and codes of the user identified by a valid `id_token_hint`. It SHALL then redirect to a registered `post_logout_redirect_uri` with the `state`, or show a confirmation page when no URI is given.

#### Scenario: Unregistered logout redirect

- **WHEN** the `post_logout_redirect_uri` is not registered for the client
- **THEN** an error page with status 400 is returned

### Requirement: Resource overrides

A configured resource that matches a request under the path prefix SHALL be used in place of the plugin's own response.

#### Scenario: Simulated token failure

- **WHEN** a resource matches `POST /oidc/token` and returns status 503
- **THEN** the client receives status 503
