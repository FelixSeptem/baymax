# tool-aci-contract Specification

## Purpose

Provide a provider-neutral, offline contract for the agent computer interface: a deterministic bounded description template, one UTF-8-safe truncation protocol with full-content digests, and non-mutating parameter fidelity diagnostics. The capability is advisory only and never executes tools or writes runtime state.

## Requirements

### Requirement: Tool descriptions MUST use a deterministic, bounded template
`tool/aci` MUST expose `RenderToolDescription` under `tool_aci_contract.v1`. The rendered text MUST use the fixed section order `Purpose`, `Use when`, `Avoid when`, `Parameters`, `Side effects`, `Failure modes`, `Output`, MUST sort parameters by name, and MUST reject duplicate parameter names and text above the configured byte limit.

#### Scenario: deterministic rendering
- **WHEN** the same description input is rendered twice
- **THEN** the text, byte count and SHA-256 digest are identical

#### Scenario: overflow
- **WHEN** rendered text exceeds `MaxBytes`
- **THEN** rendering fails with `aci_description_overflow` and no truncated text is returned

### Requirement: Tool output truncation MUST use one explicit protocol
`EnforceTruncation` MUST support `head`, `tail` and `head_tail` strategies, cut only on UTF-8 rune boundaries, and return the original byte count, returned byte count, strategy, marker and the SHA-256 digest of the full original content.

#### Scenario: content within limit
- **WHEN** content does not exceed `MaxBytes`
- **THEN** it is returned unchanged with `Truncated=false` and a full digest

#### Scenario: multibyte boundary
- **WHEN** truncation would split a multi-byte UTF-8 rune
- **THEN** the cut moves to a rune boundary and the returned content stays valid UTF-8

#### Scenario: evidence reference
- **WHEN** the caller supplies an evidence reference
- **THEN** it is returned with `ReferencePresent=true`; otherwise the result honestly reports `ReferencePresent=false`

### Requirement: Parameter fidelity MUST be reported without mutation
`CheckParameterFidelity` MUST validate arguments against an object schema and report `missing_required`, `unexpected_argument`, `type_mismatch` and `enum_mismatch` without modifying the schema or arguments. Undeclared arguments MUST only be rejected when `additionalProperties` is `false`.

#### Scenario: strict schema
- **WHEN** `additionalProperties=false` and an undeclared argument is supplied
- **THEN** the result contains `unexpected_argument`

#### Scenario: permissive schema
- **WHEN** `additionalProperties` is absent and an undeclared argument is supplied
- **THEN** the result does not report an issue for that argument

#### Scenario: stable digests
- **WHEN** the same schema and arguments are checked
- **THEN** `SchemaDigest` and `ArgsDigest` are stable and the input maps are unchanged

### Requirement: ACI contract MUST remain offline and read-only
The contract MUST NOT execute tools, perform I/O, write diagnostics, or alter runtime configuration. It only produces host-consumed advisory facts.

#### Scenario: no side effects
- **WHEN** any ACI function runs
- **THEN** no external state is read or written and no tool is invoked
