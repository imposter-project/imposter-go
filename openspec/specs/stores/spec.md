# stores Specification

## Purpose

Defines how data is kept in named stores, the available storage backends and the HTTP API for managing stored data.

## Requirements

### Requirement: Storage backend selection

The engine SHALL keep stores in memory by default. `IMPOSTER_STORE_DRIVER` SHALL select Redis with `store-redis` or DynamoDB with `store-dynamodb`.

#### Scenario: Default backend

- **WHEN** `IMPOSTER_STORE_DRIVER` is unset
- **THEN** items are held in memory and lost when the process stops

### Requirement: Request store

The store named `request` SHALL be separate for each HTTP request and held in memory regardless of the selected backend.

#### Scenario: Two requests

- **WHEN** one request saves an item in the `request` store
- **THEN** a later request cannot read that item

### Requirement: Redis backend

The Redis backend SHALL connect using `REDIS_ADDR` and `REDIS_PASSWORD`. Items SHALL expire after `IMPOSTER_STORE_REDIS_EXPIRY`, a duration such as `30m`, and SHALL NOT expire when it is unset.

#### Scenario: Expiry configured

- **WHEN** `IMPOSTER_STORE_REDIS_EXPIRY=30m` is set and an item is stored
- **THEN** the item expires after 30 minutes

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

### Requirement: DynamoDB backend

The DynamoDB backend SHALL use the table in `IMPOSTER_STORE_DYNAMODB_TABLE` and the region in `IMPOSTER_STORE_DYNAMODB_REGION`, or `AWS_REGION` when that is unset. `AWS_ENDPOINT_URL` SHALL override the service endpoint.

#### Scenario: Region fallback

- **WHEN** only `AWS_REGION` is set
- **THEN** the backend uses that region

### Requirement: DynamoDB expiry attribute

When `IMPOSTER_STORE_DYNAMODB_TTL` is a positive number of seconds, the DynamoDB backend SHALL write each item's expiry time to the attribute named by `IMPOSTER_STORE_DYNAMODB_TTL_ATTRIBUTE`, or `ttl` when that is unset.

#### Scenario: Expiry attribute

- **WHEN** `IMPOSTER_STORE_DYNAMODB_TTL=300` is set and an item is stored
- **THEN** its `ttl` attribute is the Unix time 300 seconds later

### Requirement: In-memory expiry

In-memory items SHALL expire after the number of seconds in `IMPOSTER_STORE_INMEMORY_TTL`, and SHALL NOT expire when it is unset.

#### Scenario: Item read after expiry

- **WHEN** `IMPOSTER_STORE_INMEMORY_TTL=60` is set and an item is read 61 seconds after it was stored
- **THEN** the item is not found

### Requirement: Key prefix

When `IMPOSTER_STORE_KEY_PREFIX` is set, the engine SHALL add it and a full stop to the start of each item key in the backend, and remove them from keys it returns.

#### Scenario: Prefixed key

- **WHEN** the prefix is `test` and the item `a` is saved
- **THEN** the backend key is `test.a`
- **AND** listing the store returns the key `a`

### Requirement: Preloaded data

The engine SHALL fill stores at startup from `system.stores.NAME.preloadFile`, a JSON object file within the configuration directory, and from `preloadData`. Inline data SHALL replace items with the same key from the file.

#### Scenario: Inline data

- **WHEN** `preloadData` defines `colour: blue` for the store `example`
- **THEN** the item is available to the first request

#### Scenario: Preload file outside the directory

- **WHEN** `preloadFile` refers to a file outside the configuration directory
- **THEN** startup fails

### Requirement: Read stored data over HTTP

`GET /system/store/NAME` SHALL return all items as a JSON object, limited to keys starting with the `keyPrefix` query parameter when it is given. `GET /system/store/NAME/KEY` SHALL return one item, as plain text for strings and JSON otherwise.

#### Scenario: Missing item

- **WHEN** a client requests an item that does not exist
- **THEN** the response status is 404

#### Scenario: Unsupported response format

- **WHEN** a client lists a store with an `Accept` header that does not allow JSON
- **THEN** the response status is 406

### Requirement: Save data over HTTP

`PUT /system/store/NAME/KEY` SHALL save the request body as a string, returning 201 for a new item and 200 for an existing one. `POST /system/store/NAME` SHALL save every entry of a JSON object and return 200.

#### Scenario: New item

- **WHEN** a client sends `PUT /system/store/example/a` and the item does not exist
- **THEN** the response status is 201

#### Scenario: Invalid JSON

- **WHEN** a client sends a `POST` with a body that is not valid JSON
- **THEN** the response status is 400

### Requirement: Delete data over HTTP

`DELETE /system/store/NAME/KEY` SHALL delete the item and return 204. With the in-memory and Redis backends, `DELETE /system/store/NAME` SHALL delete the whole store and return 204.

#### Scenario: Delete an item

- **WHEN** a client deletes the item `a`
- **THEN** the response status is 204
- **AND** the item can no longer be read
