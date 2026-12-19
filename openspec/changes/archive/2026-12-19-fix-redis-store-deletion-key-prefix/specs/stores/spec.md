# Spec Delta

## MODIFIED Requirements

### Requirement: Redis namespace isolation

When using Redis, listing or deleting stored data SHALL treat store names, configured key prefixes and requested key prefixes as literal text. Redis glob metacharacters SHALL NOT widen an operation beyond the exact requested namespace, and keys outside that namespace SHALL NOT be read or deleted. When a configured key prefix is set, the namespace of a whole-store operation SHALL include that prefix, so a whole-store operation affects only keys stored under it.

#### Scenario: Wildcard in a store name

- **GIVEN** separate stores named `*` and `other` contain values in the same Redis database
- **WHEN** a client lists or deletes the store named `*`
- **THEN** only values in the literal `*` store are returned or deleted
- **AND** values in the `other` store remain unchanged

#### Scenario: Wildcard in a requested key prefix

- **GIVEN** one store contains keys beginning with `prefix*` and `prefix-other`
- **WHEN** a client lists the store with `keyPrefix=prefix*`
- **THEN** only keys beginning with the literal text `prefix*` are returned

#### Scenario: Character class in a store name or key prefix

- **GIVEN** similarly named stores or key prefixes exist, including literal names containing `[` and `]`
- **WHEN** a client lists or deletes data using a store name, configured key prefix or requested key prefix containing a character-class pattern
- **THEN** the pattern characters are treated literally and keys outside the exact literal namespace are not returned or deleted

#### Scenario: Unexpected key returned by a scan

- **GIVEN** a Redis scan returns a key outside the requested literal namespace
- **WHEN** the backend processes the scan result
- **THEN** the unexpected key is neither read nor deleted

#### Scenario: Whole-store deletion with a configured key prefix

- **GIVEN** one store contains values stored through two instances configured with key prefixes `alpha` and `beta` in the same Redis database
- **WHEN** the instance configured with `IMPOSTER_STORE_KEY_PREFIX=alpha` deletes the store
- **THEN** only values stored under the `alpha` prefix are deleted
- **AND** values stored under the `beta` prefix remain unchanged

#### Scenario: Whole-store deletion without a configured key prefix

- **GIVEN** a store contains values in a Redis database and no key prefix is configured
- **WHEN** the store is deleted
- **THEN** every value in that store is deleted
- **AND** values in other stores remain unchanged
