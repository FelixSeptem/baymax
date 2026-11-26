# durability-recovery-guarantee-matrix Specification

## Purpose
TBD - created by archiving change durability-recovery-guarantee-matrix. Update Purpose after archive.

## Requirements

### Requirement: The repository SHALL maintain one canonical durability and recovery guarantee matrix
`docs/runtime-harness-architecture.md` MUST contain a matrix that maps every recoverable source owner to its stable identity, durable record, claim/fencing rule, replay/cursor surface, supported restore scope, explicit non-guarantees and authoritative evidence path.

#### Scenario: host evaluates a restore path
- **WHEN** a host needs to know whether a given execution form can be restored
- **THEN** the matrix identifies the owning package, the verified pause reasons, the deployment profile, and the explicit unsupported combinations without requiring the host to infer capability from package names, DTOs or examples

#### Scenario: owner is not listed
- **WHEN** an execution form or pause reason is absent from the matrix
- **THEN** the documented default is `unsupported_capability` or `recovery-required`, not an implicit fallback to a supported path

### Requirement: The matrix MUST link to owner contracts instead of duplicating them
Each matrix row MUST reference the authoritative owner README or spec and MUST NOT restate error taxonomies, byte limits or test steps that can drift from the owner contract.

#### Scenario: owner contract changes
- **WHEN** an owner changes its error classification, retention bound or deployment profile
- **THEN** the matrix continues to point at that owner document and the owner change must update the matrix row in the same change

#### Scenario: matrix is used as capability evidence
- **WHEN** a reader cites the matrix to claim a capability
- **THEN** the claim is valid only if the row links to owner evidence and the deployment profile is explicitly marked as supported

### Requirement: The matrix SHALL publish a fixed guarantee vocabulary
The architecture document MUST define the distinctions between continuity and success, at-least-once and exactly-once, replay and restore, checkpoint and authorization, and admitted and committed.

#### Scenario: replay is read as restore
- **WHEN** a reader treats retained event replay as execution recovery
- **THEN** the vocabulary states that replay is read-only and cannot invoke Run, Stream, retry, resume, acknowledge, nack, tool or model calls

#### Scenario: admission is read as business commit
- **WHEN** a reader treats an accepted or admitted response as a committed business effect
- **THEN** the vocabulary states that admission only acknowledges receipt and that the host owns effect idempotency and final commit
