# evaluation-failure-trajectory-regression-samples Specification

## Purpose

Convert reference-only failed-trajectory facts into deterministic, deduplicated regression sample candidates. Samples are advisory only: the capability never writes corpus or badcase state, and exposes review-only badcase suggestions with stable failure and drift classifications.

## Requirements

### Requirement: Failed trajectories MUST yield deterministic review-only regression samples
`runtime/evalcontract` MUST expose a pure `eval_regression_sample.v1` contract that converts bounded failed-trajectory facts into regression sample candidates keyed by a stable signature. The same trajectories in any input order MUST produce the same ordering and SHA-256 digest.

#### Scenario: deterministic ordering
- **WHEN** the same failed trajectories are supplied in a different order
- **THEN** sample ordering, counts and digest are identical

### Requirement: Only failure terminal states are eligible
A trajectory MUST be rejected with `not_failure` when its terminal state is a success-like state. Eligible failure states are `failed`, `aborted`, `timed_out`, `cancelled`, `canceled`, `rejected` and `denied`.

#### Scenario: successful trajectory
- **WHEN** a trajectory reports a success terminal state
- **THEN** no badcase candidate is produced and the sample is `rejected` with reason `not_failure`

### Requirement: Required failure evidence MUST be present
A trajectory MUST include a non-empty `run_id`, `failure_class`, `corpus_item_id`, `observed_digest`, and a reproduction reference with a URI or digest. Missing evidence MUST fail closed.

#### Scenario: missing reproduction
- **WHEN** a failed trajectory has no reproduction URI or digest
- **THEN** the contract fails with `regression_sample_schema_drift`

### Requirement: Samples MUST be deduplicated by stable signature
The signature MUST cover corpus item, failure class, terminal state, observed digest, reproduction reference and any first-error reference. A signature already in the supplied signature set or earlier in the batch MUST be `duplicate` and MUST NOT produce a badcase candidate.

#### Scenario: existing signature
- **WHEN** a trajectory signature matches an existing signature
- **THEN** the sample status is `duplicate` with reason `already_registered`

#### Scenario: duplicate run step
- **WHEN** two trajectories share the same `(run_id, step_id)`
- **THEN** the contract fails with `regression_sample_duplicate_trajectory`

### Requirement: First-error references MUST correlate
When a first-error attribution reference is supplied, its run, step and corpus item MUST match the trajectory. Evidence MUST be reference-only.

#### Scenario: first-error drift
- **WHEN** the first-error reference disagrees with the trajectory run, step or corpus item
- **THEN** the contract fails with `regression_sample_first_error_drift`

### Requirement: Output MUST remain advisory and non-writing
The contract MUST NOT write corpus, badcase, experiment, diagnostics or long-term memory state. A `new` sample only exposes a review-only badcase candidate.

#### Scenario: no side effects
- **WHEN** samples are built
- **THEN** no external state is read or written and nothing is persisted

### Requirement: Replay fixtures MUST reject unknown fields and classify drift
`tool/diagnosticsreplay` MUST parse `eval_regression_sample.v1` fixtures with unknown-field rejection and return `regression_sample_fixture_schema_drift` for malformed input and `regression_sample_fixture_drift` for mismatched expectations.

#### Scenario: raw body field
- **WHEN** a fixture includes an unknown or raw-body field
- **THEN** parsing fails with `regression_sample_fixture_schema_drift`

#### Scenario: expected drift
- **WHEN** computed counts, signatures or reasons differ from the fixture expectations
- **THEN** evaluation fails with `regression_sample_fixture_drift`
