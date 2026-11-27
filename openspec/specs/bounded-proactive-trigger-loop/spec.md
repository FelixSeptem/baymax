# bounded-proactive-trigger-loop Specification

## Purpose
TBD - created by archiving change bounded-proactive-trigger-loop. Update Purpose after archive.

## Requirements

### Requirement: The proactive driver SHALL be a single-worker bounded composition
`orchestration/proactivedriver` MUST consume bounded wakeup events, obtain an `AdmissionIntent` from the existing `wakeuprouting` planner, delegate admission and execution to injected ports, and return a detached step result. It MUST NOT own a queue, scheduler, message bus, terminal state, cursor, checkpoint or retry state machine.

#### Scenario: one event executes once
- **WHEN** a trigger yields an event whose planner intent has a fresh idempotency key and admission returns `admitted`
- **THEN** the driver calls the executor exactly once and records the key as `succeeded`

#### Scenario: admission rejected
- **WHEN** admission returns `rejected`
- **THEN** the driver records `failed`, returns `StepRejected`, and never invokes the executor

### Requirement: Idempotency and budget MUST fail closed before effects
The driver MUST attempt admission at most once per idempotency key in one process, MUST NOT re-admit a non-fresh key, and MUST reject an intent without a bounded idempotency key before admission. A process-local window budget MUST stop the loop before consuming a trigger once exhausted.

#### Scenario: replayed key
- **WHEN** the same idempotency key is seen again
- **THEN** `Step` returns `duplicate` without admission or execution

#### Scenario: budget exhausted
- **WHEN** the current window already used `MaxRunsPerWindow` attempts
- **THEN** `Step` returns `ErrBudgetExhausted` and does not consume a trigger or call the planner

### Requirement: Planner failures MUST NOT claim or admit
A planner error (including missing affinity) MUST return without claiming the ledger or calling admission, so the host can retry the same trigger.

#### Scenario: unbound session
- **WHEN** the planner reports `ErrNoAffinity`
- **THEN** the driver returns that error and the ledger remains fresh for the same key

#### Scenario: unknown admission outcome
- **WHEN** admission returns a value outside `admitted|duplicate|rejected`
- **THEN** the driver records `failed` and returns `ErrInvalidAdmissionOutcome` without executing
