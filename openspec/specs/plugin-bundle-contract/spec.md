# plugin-bundle-contract Specification

## Purpose
TBD - created by archiving change plugin-bundle-contract. Update Purpose after archive.

## Requirements

### Requirement: Plugin bundles MUST be bounded and validated before any side effect

`extension/plugin` MUST validate a bundle manifest before any activation or installation side effect. The manifest MUST expose a bounded name, version, compatibility range, source, digest and at most bounded numbers of hooks, tools, skills and MCP servers. Duplicate hook or tool names inside one bundle MUST cause validation failure, and every validation failure MUST classify a stable field-level reason code.

#### Scenario: oversized bundle
- **WHEN** a bundle declares more tools than the configured maximum
- **THEN** `ValidateBundle` fails with a stable bound reason code and no lock file or descriptor is produced

#### Scenario: duplicate tool name
- **WHEN** two tools in one bundle share the same name
- **THEN** validation fails instead of silently keeping one candidate

### Requirement: Plugin contributions MUST use deterministic namespacing

Public tool names contributed by a bundle MUST be `plugin:<bundle>:<tool>`. Descriptor identity passed to `extension` MUST use `<bundle>-<hook>` or `<bundle>-<tool>` so that it satisfies the existing descriptor name pattern. Two bundles that would collapse to the same descriptor identity MUST be rejected rather than resolved by ordering.

#### Scenario: namespaced tool name
- **WHEN** bundle `demo` contributes tool `echo`
- **THEN** the public tool name is `plugin:demo:echo` and the descriptor name is `demo-echo`

#### Scenario: collapsed identity
- **WHEN** two bundles resolve to the same descriptor identity
- **THEN** the resolution fails closed with a stable conflict reason code

### Requirement: Lock application MUST be deterministic, atomic and digest-bound

The lock file MUST use a fixed schema, sort plugins by name, validate the whole document before writing, and replace the existing file atomically. A lock entry whose digest does not match the current bundle digest MUST fail closed without modifying the existing lock file. The lock expresses installation and enablement only; it MUST NOT be treated as admission or business commit.

#### Scenario: digest mismatch
- **WHEN** the installed lock digest differs from the bundle digest
- **THEN** verification fails with `plugin.digest_mismatch` and the previous lock file remains intact

#### Scenario: atomic write
- **WHEN** the lock document is invalid
- **THEN** `Save` returns before creating or replacing the target file

### Requirement: Plugin hooks MUST execute out of process with bounded resources

`extension/plugin/hookproc` MUST execute a hook in a separate process using an explicit argv without shell interpretation. The request and response MUST be single-line JSON. The runner MUST bound execution time and stdout bytes, MUST classify timeout, panic, invalid result and execution failure through the existing extension failure taxonomy, and MUST NOT retry on its own.

#### Scenario: valid allow response
- **WHEN** the hook process writes a single-line JSON response with decision `allow`
- **THEN** `Call` returns the response without modifying runtime state

#### Scenario: oversized output
- **WHEN** the hook process writes more than the configured output bound
- **THEN** `Call` fails closed with `plugin.output_overflow` and does not parse a partial document

#### Scenario: non-zero exit
- **WHEN** the hook process exits non-zero
- **THEN** `Call` classifies the failure as `extension.execution_failed` and applies the configured failure policy

### Requirement: Plugin bundles MUST NOT introduce dynamic loading or marketplace semantics

The contract MUST NOT load Go plugins, WASM modules or remote marketplace packages, MUST NOT own a global registry, and MUST NOT claim signature-based trust. Installation remains a host responsibility over local, host-provided bundles.

#### Scenario: no dynamic loading
- **WHEN** a host uses the bundle contract
- **THEN** all executable behavior comes from explicit argv processes or host-wired code, never from runtime code loading

### Requirement: Plugin hooks MUST declare a canonical lifecycle mount point
Every hook declared by a plugin bundle MUST declare a `phase` that is one of the canonical runtime lifecycle phases: `before_reasoning`, `after_reasoning`, `before_acting`, `after_acting`, `before_reply`, `after_reply`. Validation MUST fail closed for a missing or unknown phase, using the existing `plugin.missing_field` / `plugin.invalid_field` classification and the field path `hooks[i].phase`.

The phase is declarative only: `extension/plugin` MUST NOT schedule, execute, retry or terminate anything based on it, and MUST NOT write diagnostics. The host remains responsible for invoking the process hook at the declared point under the existing hooks/middleware contract.

#### Scenario: missing phase
- **WHEN** a bundle hook omits `phase`
- **THEN** `ValidateBundle` fails with `plugin.missing_field` and field `hooks[0].phase`

#### Scenario: unknown phase
- **WHEN** a bundle hook declares a phase outside the canonical set
- **THEN** `ValidateBundle` fails with `plugin.invalid_field` and field `hooks[0].phase`

#### Scenario: canonical mount points cover tool and pre-terminal points
- **WHEN** a host needs pre-tool, post-tool or pre-terminal interception
- **THEN** `before_acting`, `after_acting` and `before_reply` are valid declarative mount points, while execution timing and failure semantics remain owned by the existing runtime hooks contract

#### Scenario: phase does not execute anything
- **WHEN** a bundle with a valid phase is validated
- **THEN** no hook process is started, no runtime state changes and no diagnostics are written
