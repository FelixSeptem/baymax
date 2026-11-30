# compaction-retention-evidence Specification

## Purpose
TBD - created by archiving change compaction-retained-reasoning-audit. Update Purpose after archive.

## Requirements

### Requirement: Context compaction SHALL only rewrite model-visible message content
In the supported 0.x contract, bounded context compaction MUST operate on `ModelRequest.Messages` content only. It MUST NOT rewrite `ModelRequest.Input` or `ModelRequest.ToolResult`, and it MUST NOT remove messages that carry the `system` role or protected markers configured by the assembler.

#### Scenario: truncate compaction under pressure
- **WHEN** the pressure zone triggers truncate compaction
- **THEN** system and protected messages are preserved verbatim, eligible long messages are squashed, and `Input` / `ToolResult` are unchanged

#### Scenario: semantic compaction under pressure
- **WHEN** the pressure zone triggers semantic compaction
- **THEN** system and protected messages are not sent to the summarization model, are preserved verbatim, and the message count is unchanged

### Requirement: Plan notebook state MUST remain outside compaction input
The React Plan Notebook MUST remain a runner-owned control object used by plan-change hooks and diagnostics. It MUST NOT be injected into `ModelRequest.Messages`, and compaction MUST NOT be described as preserving or restoring it.

#### Scenario: host expects plan state in the model request
- **WHEN** a host expects plan notebook state to be visible to the model or retained by compaction
- **THEN** that expectation is unsupported; plan state is available only through hook/diagnostics owners

#### Scenario: compaction runs while plan notebook is enabled
- **WHEN** plan notebook is enabled and compaction rewrites message content
- **THEN** the notebook lifecycle is unaffected because it is not part of the compaction input

### Requirement: Reasoning retention MUST NOT be claimed by compaction
Reasoning summary remains an event-stream semantic until an explicit projection into `types.Message` exists. Compaction MUST NOT be claimed to retain, compress or restore reasoning state.

#### Scenario: host expects reasoning to survive compaction
- **WHEN** documentation, example or diagnostic claims reasoning is retained across compaction
- **THEN** it is invalid unless the same change adds an explicit reasoning-to-message projection, configuration, diagnostics and threshold governance

#### Scenario: reasoning-only context pressure
- **WHEN** reasoning deltas were streamed but never projected into messages
- **THEN** compaction has no reasoning input to preserve, and the documented boundary applies
