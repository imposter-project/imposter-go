# scheduled-tasks Specification

## Purpose

Defines jobs that run on a timer for as long as the engine is running, independently of incoming requests.

## Requirements

### Requirement: Schedule triggers

The engine SHALL run the steps of each entry under the top-level `schedules` on the interval given by `every` or the standard five-field expression given by `cron`.

#### Scenario: Interval schedule

- **WHEN** a schedule sets `every: 30s`
- **THEN** its steps first run 30 seconds after the schedule starts

#### Scenario: Cron schedule

- **WHEN** a schedule sets `cron: "0 * * * *"`
- **THEN** its steps run at the start of each hour

### Requirement: Schedule validation

The engine SHALL refuse to start unless each top-level schedule has exactly one valid `every` or `cron`, at least one step, no response and a `limit` that is not negative.

#### Scenario: Both triggers set

- **WHEN** a schedule sets both `every` and `cron`
- **THEN** startup fails with an error identifying the schedule

### Requirement: Run limit

A schedule SHALL stop after `limit` runs. When `limit` is omitted or 0, `IMPOSTER_SCHEDULE_LIMIT` SHALL apply. When neither sets a limit, the schedule SHALL run until the engine stops.

#### Scenario: Limit reached

- **WHEN** a schedule sets `limit: 3`
- **THEN** its steps run three times and then no more

#### Scenario: Default limit

- **WHEN** a schedule has no `limit` and `IMPOSTER_SCHEDULE_LIMIT=10` is set
- **THEN** its steps run ten times and then no more

### Requirement: No overlapping runs

The engine SHALL NOT start a run of a schedule until its previous run has finished.

#### Scenario: Slow run

- **WHEN** a run takes longer than the schedule's interval
- **THEN** the next run starts only after the slow run has finished

### Requirement: Separate run data

Each run SHALL have its own request store.

#### Scenario: Value from an earlier run

- **WHEN** a run saves a value in the `request` store
- **THEN** the next run cannot read it

### Requirement: Failed runs

When a step fails, the engine SHALL log an error and keep the schedule active.

#### Scenario: Remote service unavailable

- **WHEN** a run fails because its remote step cannot connect
- **THEN** the schedule runs again at its next scheduled time
