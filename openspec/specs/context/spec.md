# context Specification

## Purpose
TBD - created by archiving change introduce-context-precompaction-budget-ladder. Update Purpose after archive.

## Requirements

### Requirement: Pre-compaction shapers MUST be opt-in and bounded
When `context_assembler.pre_compaction.enabled` is true, the assembler MUST apply a tool-result budget and a read-time projection before pressure compaction and token estimation. When the flag is false, message content and stage diagnostics MUST remain unchanged.

The shapers MUST NOT modify system messages, protected messages, non-tool messages, or the caller's input slice. They MUST NOT produce an output longer than the input, and repeated application to the same messages MUST produce the same output and counters.

#### Scenario: disabled by default
- **WHEN** `pre_compaction.enabled` is false
- **THEN** `ModelRequest.Messages` are returned byte-for-byte unchanged and all pre-compaction counters are zero

#### Scenario: oversized tool result
- **WHEN** a non-protected `role=tool` message exceeds `tool_result_max_runes`
- **THEN** its content is replaced by a reference-only placeholder containing a stable digest and original rune length, and the message remains a `role=tool` message

#### Scenario: protected tool result
- **WHEN** a `role=tool` message matches system or protected keywords
- **THEN** its content is preserved byte-for-byte and no counter is incremented for that message

#### Scenario: read-time projection
- **WHEN** the number of non-protected tool-result messages exceeds `keep_recent_tool_results`
- **THEN** only the most recent N remain intact and earlier ones are replaced by elided placeholders without deleting messages

#### Scenario: input immutability
- **WHEN** the shapers run
- **THEN** the caller's original `[]types.Message` is not mutated

### Requirement: Pre-compaction diagnostics MUST be additive and bounded
`AssembleStage` MUST expose `pre_compaction_enabled`, `pre_compaction_tool_result_budgeted`, `pre_compaction_read_time_projected` and `pre_compaction_saved_runes` as additive, nullable, default-safe fields. These fields MUST NOT change QueryRuns ownership, terminal semantics or replay contracts.

#### Scenario: counters reflect actual replacements
- **WHEN** one tool result is budgeted and two older results are projected
- **THEN** the counters report one budgeted item, two projected items and a non-negative saved-rune count

#### Scenario: no second ledger
- **WHEN** pre-compaction shapers run
- **THEN** no journal, spill, handoff or budget fact is written or mutated
