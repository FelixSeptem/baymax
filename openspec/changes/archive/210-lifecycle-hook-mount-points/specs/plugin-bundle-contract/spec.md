## ADDED Requirements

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
