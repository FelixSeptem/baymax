# multi-thread-session-parallel-semantics Specification

## Purpose
TBD - created by archiving change multi-thread-session-parallel-semantics. Update Purpose after archive.

## Requirements

### Requirement: Thread SHALL be a causal Run-chain scope, not an execution parallelism unit
In the supported 0.x contract, a thread MUST identify a causal Run chain inside one session. It MUST participate in identity, idempotency and observability only, and MUST NOT change instance affinity, input lanes, checkpoint indexing, cursor scope or terminal arbitration.

#### Scenario: thread-scoped wakeup
- **WHEN** an event targets a thread of a session
- **THEN** routing resolves the same owning instance as the session, and only the idempotency identity differs

#### Scenario: host requests parallel threads
- **WHEN** a host expects two threads of one session to execute concurrently with independent input or terminal state
- **THEN** the runtime does not provide that behavior and the host must use teams or separate sessions

### Requirement: Session parallelism MUST be expressed by existing owners
A session MUST advance at most one active Run in the supported contract. Parallelism MUST be expressed through `orchestration/teams` strategies or through distinct sessions. Teams parallelism MUST NOT be presented as session thread support, and same-session concurrent-Run policy MUST remain an explicit source-owned `ProtocolRunAdmission` projection rather than runtime queueing or locking.

#### Scenario: teams parallel run
- **WHEN** a host needs parallel task execution
- **THEN** it uses `orchestration/teams` with its own task records, without claiming session thread semantics

#### Scenario: same-session concurrent submission
- **WHEN** a source wants to describe same-session concurrency
- **THEN** it declares the policy and outcome through the admission projection; the runtime does not arbitrate cross-Run session state

### Requirement: Parallel thread support MUST NOT be claimed before four-scope support exists
Until runtime input, checkpoint key, event cursor and terminal arbitration all carry thread scope, parallel threads MUST remain unsupported and MUST NOT share pending steering slots, follow-up queues, session cursors, checkpoint indexes or terminal outcomes. Reopening the decision MUST provide tests for these negative cases plus a deployment and rollback boundary, reusing the existing arbiter and recovery owners.

#### Scenario: unsupported parallel threads
- **WHEN** any documentation, example or diagnostic claims parallel threads in one session
- **THEN** it is invalid unless the four affected scopes and the negative-case tests are delivered in the same change

#### Scenario: cursor or checkpoint collision
- **WHEN** two threads of one session would write the same session cursor or resolve the same checkpoint index
- **THEN** the behavior is rejected as unsupported rather than silently shared
