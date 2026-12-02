# extension-initialization-order Specification

## Purpose
TBD - created by archiving change introduce-extension-initialization-order-contract. Update Purpose after archive.

## Requirements

### Requirement: Extension bootstrap phases MUST be ordered and complete
`extension/initorder` MUST accept a versioned `extension_init_order.v1` input containing at most one event per canonical phase: `config_validated`, `trust_established`, `extensions_activated`, `tools_exposed`. All four phases MUST be present and in that relative order.

#### Scenario: canonical order
- **WHEN** all four phases are present in canonical order with a source
- **THEN** validation succeeds with a stable digest and the canonical order is returned

#### Scenario: missing phase
- **WHEN** any canonical phase is absent
- **THEN** validation fails with `init_order_missing_phase`

#### Scenario: duplicate or unknown phase
- **WHEN** a phase appears twice or an unknown phase appears
- **THEN** validation fails with `init_order_duplicate_phase` or `init_order_unknown_phase`

### Requirement: Trust MUST precede extension activation
`extensions_activated` MUST NOT appear before `trust_established`. Extension loading, hook registration, and MCP server activation MUST be treated as post-trust phases.

#### Scenario: extension before trust
- **WHEN** extension activation is declared before trust establishment
- **THEN** validation fails with `init_order_extension_before_trust`

### Requirement: Tools MUST NOT be exposed before extensions are activated
`tools_exposed` MUST NOT appear before `extensions_activated`.

#### Scenario: tools before activation
- **WHEN** tool exposure is declared before extension activation
- **THEN** validation fails with `init_order_tools_before_activation`

### Requirement: Validation MUST be pure and non-authorizing
`Validate` MUST NOT perform I/O, start subprocesses, call models, or replace authorization. A successful result only proves the declared phase order.

#### Scenario: no side effects
- **WHEN** validation succeeds or fails
- **THEN** no external state is read or written and the host remains responsible for authorization
