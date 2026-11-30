## ADDED Requirements

### Requirement: Model-visible entries MUST provide verifiable provenance when the host declares provenance support
When a host resolver implements `hostprojection.ProvenanceResolver`, every entry resolved from an admitted descriptor MUST come with exactly one `EntryProvenance` whose reference and digest match the admitted `SourceReference` and whose length equals the resolved byte length of role plus content. Validation MUST fail closed before any material is injected, using the stable classifications `host_context.provenance_missing`, `host_context.provenance_malformed` and `host_context.provenance_mismatch`.

Provenance records MUST contain only reference, digest and length. They MUST NOT retain source bodies, grant authorization, or count as business commitment evidence.

#### Scenario: missing provenance facts
- **WHEN** a provenance-capable resolver cannot provide a record for an admitted reference
- **THEN** resolution fails with `host_context.provenance_missing` and returns no partial materials

#### Scenario: identity drift
- **WHEN** the provided reference or digest differs from the admitted descriptor entry
- **THEN** resolution fails with `host_context.provenance_mismatch` at `provenance.identity`

#### Scenario: length drift
- **WHEN** the provided length differs from the resolved role plus content byte length
- **THEN** resolution fails with `host_context.provenance_mismatch` at `provenance.length`

#### Scenario: legacy resolver without provenance support
- **WHEN** a resolver does not implement `ProvenanceResolver`
- **THEN** the existing `Resolve` contract applies unchanged and no provenance is fabricated

#### Scenario: assembler injection
- **WHEN** the assembler resolves host projection material through a provenance-capable resolver
- **THEN** provenance is verified before messages are appended, and a mismatch produces no partial injection

#### Scenario: correlated restore
- **WHEN** a projected handoff is restored with a provenance-capable resolver
- **THEN** binding verification runs before resolution and provenance verification still applies

### Requirement: Provenance records MUST remain non-durable and non-authoritative
Provenance records MUST NOT be written to replay fixtures, handoff records, diagnostics or QueryRuns fields, and MUST NOT be treated as source authorization, effect idempotency or business commit evidence.

#### Scenario: record serialization attempt
- **WHEN** a host wants to persist provenance for troubleshooting
- **THEN** only reference, digest and length may be retained, under host ownership, and they do not restore authorization
