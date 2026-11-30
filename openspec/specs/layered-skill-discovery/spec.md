# layered-skill-discovery Specification

## Purpose
TBD - created by archiving change layered-agents-md-instruction-loading. Update Purpose after archive.

## Requirements

### Requirement: Layered skill discovery SHALL be opt-in
`skill/loader` MUST keep the existing single-root discovery behavior unless `runtime.skill.discovery.ancestor_layers` is explicitly enabled. When disabled, `global_root` and ancestor traversal MUST be ignored.

#### Scenario: ancestor layers disabled
- **WHEN** `ancestor_layers=false` and only a base root is configured
- **THEN** discovery returns only the base root's skills and behaves identically to the pre-change contract

#### Scenario: ancestor layers enabled
- **WHEN** `ancestor_layers=true`
- **THEN** discovery merges global root, ancestor layers and the base root in that order

### Requirement: Layer precedence SHALL favor the most specific layer
Layers MUST be ordered from global root (lowest precedence), through ancestor directories from outermost to innermost, to the base root (highest precedence). For the same skill name, a later layer MUST override an earlier layer. Within one layer, first-wins MUST be preserved.

#### Scenario: duplicated skill name across layers
- **WHEN** the same skill name exists in global, ancestor and current layers
- **THEN** the current layer's spec is returned

#### Scenario: hybrid mode within one layer
- **WHEN** `mode=hybrid` and both `AGENTS.md` and folder discovery contribute the same name in one layer
- **THEN** the `AGENTS.md` spec wins inside that layer, and layer precedence still applies across layers

### Requirement: Ancestor traversal MUST be bounded
`runtime.skill.discovery.max_layer_depth` MUST bound the number of ancestor layers per base root (default 8, allowed 0..32, 0 meaning default). Layers beyond the budget MUST NOT be discovered.

#### Scenario: depth budget reached
- **WHEN** `max_layer_depth=1` and a base root has two ancestor directories
- **THEN** only the nearest ancestor layer participates

#### Scenario: invalid depth
- **WHEN** `max_layer_depth` is greater than 32
- **THEN** configuration validation fails with `runtime.skill.discovery.max_layer_depth`

### Requirement: Global root MUST fail closed when unreadable
When `global_root` is configured and `ancestor_layers=true`, it MUST be an absolute, readable directory; otherwise discovery MUST fail fast with a stable `runtime.skill.discovery.global_root` error prefix.

#### Scenario: missing global root
- **WHEN** `global_root` points to a missing directory
- **THEN** discovery returns an error containing `runtime.skill.discovery.global_root`

#### Scenario: relative global root
- **WHEN** `global_root` is relative and `ancestor_layers=true`
- **THEN** configuration validation rejects it

### Requirement: Layered discovery SHALL report additive diagnostics
The `skill.discovered` event MUST include additive `ancestor_layers` and `layer_count` fields without changing existing fields.

#### Scenario: successful layered discovery
- **WHEN** layered discovery completes
- **THEN** the event reports `ancestor_layers=true` and the effective layer count
