# Spec Delta

## ADDED Requirements

### Requirement: Parameter-only and wildcard paths

A resource or interceptor whose path consists only of path parameters, or only of a trailing wildcard, SHALL match a request whose path fits it, even when it declares no other criteria. Such a path SHALL count for less than a literal segment when choosing the best match.

#### Scenario: Parameter-only path

- **WHEN** the only resource has path `/{id}` and no other criteria, and the request path is `/abc`
- **THEN** the resource matches

#### Scenario: Wildcard-only path

- **WHEN** the only resource has path `/*` and no other criteria, and the request path is `/a/b/c`
- **THEN** the resource matches

#### Scenario: Literal path preferred

- **WHEN** one resource has path `/{id}`, another has path `/abc`, and the request path is `/abc`
- **THEN** the resource with path `/abc` handles the request
