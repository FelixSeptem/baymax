# long-running-tool-resume-capability-negotiation Specification

## Purpose
TBD - created by archiving change long-running-tool-resume-capability-negotiation. Update Purpose after archive.

## Requirements

### Requirement: Resumable tools MUST explicitly declare their boundaries
A tool that returns a pending action with `Resumable=true` MUST implement `types.ToolResumeDeclarer` and return a valid `ToolResumeSpec` with `Mode=checkpoint`. Tools that do not implement the interface remain non-resumable.

#### Scenario: tool declares whole invocation
- **WHEN** a tool declares `ToolResumeSpec{Mode: checkpoint}` and returns a resumable pending action without a named safe point
- **THEN** the dispatcher admits the pending action and the runner may checkpoint at the tool boundary

#### Scenario: tool declares named safe point
- **WHEN** a tool declares safe points and returns a resumable pending action naming one of them
- **THEN** the dispatcher admits the pending action and the reference carries the declared `safe_point`

### Requirement: Undeclared resumability MUST fail closed
If a tool result claims `Resumable=true` without a valid declaration, or the referenced safe point is not declared, the dispatcher MUST convert the call to a typed tool failure with stable `reason_code=tool_resume_unsupported`, MUST clear the pending action, and MUST NOT pause or persist a checkpoint.

#### Scenario: undeclared tool
- **WHEN** a tool without `ResumeSpec` returns `Resumable=true`
- **THEN** the outcome is a tool error with `reason_code=tool_resume_unsupported`, no pending action reaches the runner, and no checkpoint is written

#### Scenario: invalid declaration
- **WHEN** a declared spec is invalid (unsupported mode, oversized, duplicated or whitespace-containing safe point)
- **THEN** negotiation returns `ErrToolResumeDeclaration` and the call fails closed the same way

#### Scenario: undeclared named safe point
- **WHEN** a tool declares only named boundaries and the pending action names a different one
- **THEN** negotiation returns `ErrToolResumeUnsupported` and no pause is admitted

### Requirement: Declared resume MUST reuse existing checkpoint material
A declared resume MUST reuse the existing `native_continuation.v1` material; completed tool outcomes MUST NOT be re-executed and only pending calls MAY be replayed. Run and Stream MUST apply the same negotiation and resume semantics.

#### Scenario: process exits after a completed effect
- **WHEN** the process exits after a declared tool effect completed and a checkpoint was persisted
- **THEN** resume injects the completed outcome, does not re-invoke the completed tool, and continues from the same iteration in both Run and Stream

### Requirement: Resume negotiation fields MUST be bounded and non-authoritative
`DynamicActionReference.safe_point` (≤128 bytes) and `effect_key` (≤256 bytes) MUST be trimmed and validated. `effect_key` is a host idempotency hint only; Baymax MUST NOT deduplicate effects, maintain an effect ledger, or claim exactly-once.

#### Scenario: effect key is treated as exactly-once
- **WHEN** a host treats a persisted `effect_key` as proof that an effect ran once
- **THEN** the contract states that Baymax only forwards the key and the host owns deduplication

#### Scenario: invalid reference field
- **WHEN** a pending action carries an oversized or whitespace-containing safe point or effect key
- **THEN** `DynamicActionReference.Validate` rejects it before any checkpoint is created
