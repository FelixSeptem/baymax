# tool-surface-projection Specification

## Purpose
TBD - created by archiving change introduce-tool-surface-progressive-disclosure. Update Purpose after archive.

## Requirements

### Requirement: Tool surface projection MUST be bounded and admission-aware
`tool/surfaceprojection` MUST accept only a versioned `tool_surface_projection.v1` snapshot of already-admitted tools. It MUST reject raw schema bodies and MUST require a 64-character lowercase SHA-256 digest plus a bounded schema byte count for every tool.

Input size, tool count, name bytes, description bytes, and schema bytes MUST be bounded. Violations MUST fail fast with stable error codes.

#### Scenario: missing admission
- **WHEN** any tool has `admitted=false`
- **THEN** projection fails with `projection_missing_admission` and returns no partial result

#### Scenario: duplicate identity
- **WHEN** two tools share an ID or name
- **THEN** projection fails with `projection_duplicate_tool`

#### Scenario: schema overflow
- **WHEN** a tool's schema byte count is negative or exceeds `MaxSchemaBytes`
- **THEN** projection fails with `projection_schema_overflow`

### Requirement: Deny and allow filtering MUST precede disclosure
Denied tools and tools outside a non-empty allowlist MUST NOT appear in the model-visible `full` or `deferred` sets. Deny MUST win over allow. Excluded tools MUST be reported only in `denied`.

#### Scenario: deny wins
- **WHEN** a tool appears in both `deny_tools` and `allow_tools`
- **THEN** it is excluded from `full` and `deferred` and listed in `denied`

#### Scenario: allowlist
- **WHEN** `allow_tools` is non-empty
- **THEN** only listed tools remain visible and the result records `tool_surface_allowlist_applied`

### Requirement: Schema disclosure MUST be deterministic and progressive
When `defer_schemas` is true, at most `max_full_schemas` tools MUST keep full schemas. Tools marked `prefer_deferred` or beyond the limit MUST be deferred with `schema_present=false` while retaining name, description, digest, and original byte count. Ordering MUST be deterministic by name then id, and the result digest MUST be stable for identical inputs.

#### Scenario: overflow deferral
- **WHEN** more tools qualify for full schemas than `max_full_schemas`
- **THEN** the excess tools appear in `deferred` with no schema body and the result records saved schema bytes

#### Scenario: deterministic replay
- **WHEN** the same input is projected twice
- **THEN** ordering, reason codes, and digest are identical

### Requirement: Projection MUST NOT execute or record
The package MUST NOT call models, execute tools, access the network or filesystem, or write `RuntimeRecorder` events. It only computes a result value for the host.

#### Scenario: host-owned side effects
- **WHEN** projection succeeds
- **THEN** no external state is read or written and the host remains responsible for applying the result
