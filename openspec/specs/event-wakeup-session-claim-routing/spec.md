# event-wakeup-session-claim-routing Specification

## Purpose
TBD - created by archiving change event-wakeup-session-claim-routing. Update Purpose after archive.

## Requirements

### Requirement: Wakeup routing SHALL produce a deterministic, read-only admission plan
`orchestration/wakeuprouting.Router.Plan` MUST resolve the session's owning instance through the existing affinity contract and return an `AdmissionIntent` whose identity is derived deterministically from source, event, session and thread. It MUST NOT execute a handler, submit an admission, acknowledge the event or advance a cursor.

#### Scenario: bound session
- **WHEN** a session is bound to a live instance and an event carries its routing key
- **THEN** Plan returns the owning instance/endpoint and a stable idempotency key, and performs only affinity and liveness reads

#### Scenario: same wakeup replayed
- **WHEN** the same source/event/session/thread is planned twice
- **THEN** both intents carry the same idempotency key, and the host remains responsible for CAS deduplication

#### Scenario: host submits the intent
- **WHEN** the host receives an intent
- **THEN** admission and any execution remain the responsibility of `AdmitHostPlan` or runtime input admission; Plan alone has no side effects

### Requirement: Missing or stale affinity MUST fail closed
When affinity is unbound, points at a missing instance, or the backend is unavailable, Plan MUST return the corresponding typed error and MUST NOT fall back to an arbitrary live instance.

#### Scenario: unbound session
- **WHEN** `ResolveSession` reports `ErrSessionUnbound`
- **THEN** Plan returns `ErrNoAffinity` and no intent

#### Scenario: owner instance is gone
- **WHEN** the bound instance is absent from the live instance list or affinity reports `ErrAffinityLost`
- **THEN** Plan returns `ErrAffinityLost` and no intent

#### Scenario: registry unavailable
- **WHEN** the affinity backend errors for any other reason
- **THEN** Plan returns `ErrAffinityUnavailable` and no intent

### Requirement: Routing inputs MUST be bounded and thread-scoped
Event, source, session, thread and endpoint values MUST be bounded single tokens. Thread scope MUST participate in the routing identity without changing instance affinity.

#### Scenario: thread-scoped routing
- **WHEN** the same event targets two threads of one session
- **THEN** both intents resolve the same instance, but their idempotency keys differ

#### Scenario: oversized or padded input
- **WHEN** any routing input exceeds its bound, is empty, or contains whitespace/control characters
- **THEN** Plan returns `ErrInvalidWakeup` before any affinity lookup
