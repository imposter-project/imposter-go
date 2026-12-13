# fake-data Specification

## Purpose

Defines the realistic random values supplied by the `fake-data` external plugin for templates and OpenAPI examples.

## Requirements

### Requirement: Plugin activation

The engine SHALL generate fake data only when the `fake-data` external plugin is loaded and named by a configuration. Otherwise, fake-data placeholders SHALL be replaced with their default or an empty string.

#### Scenario: Plugin not loaded

- **WHEN** a template contains `${fake.Name.firstName}` and the plugin is not loaded
- **THEN** the placeholder is replaced with an empty string

### Requirement: Template placeholders

Templates SHALL support `${fake.CATEGORY.PROPERTY}` with the categories `Name`, `Internet`, `Address`, `PhoneNumber`, `Company`, `Lorem`, `Color`, `Number`, `Bool`, `Finance` and `Date`. Names SHALL be matched without regard to case.

#### Scenario: First name

- **WHEN** a templated response contains `${fake.Name.firstName}`
- **THEN** it is replaced with a generated first name

#### Scenario: Unknown property

- **WHEN** a template contains `${fake.Name.unknown:-none}`
- **THEN** it is replaced with `none`

### Requirement: Specification extension

When an OpenAPI schema without an example has `x-fake-data: Category.property`, the engine SHALL use a generated value of that kind in the generated example, converted to the schema's type.

#### Scenario: Extension on a property

- **WHEN** a property has `x-fake-data: Color.name`
- **THEN** the generated example contains a colour name for that property

### Requirement: Values from property names

When generating an OpenAPI example, the engine SHALL use fake data for properties with recognised names, such as `firstName`, `email` or `city`, that have neither an example nor usable `x-fake-data`.

#### Scenario: Recognised name

- **WHEN** a string property is named `email` and has no example
- **THEN** the generated example contains an email address

### Requirement: Values from formats

The engine SHALL use fake data for OpenAPI strings with the format `email`, `uri`, `hostname`, `ipv4`, `ipv6`, `password`, `date-time` or `date` when no example, `x-fake-data` value or recognised property name applies.

#### Scenario: Recognised format

- **WHEN** a property named `contact` has format `email` and no example
- **THEN** the generated example contains an email address
