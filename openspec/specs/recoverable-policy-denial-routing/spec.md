# recoverable-policy-denial-routing Specification

## Purpose
TBD - created by archiving change introduce-recoverable-policy-denial-routing. Update Purpose after archive.

## Requirements

### Requirement: Recoverable policy denial MUST be opt-in
`security.tool_governance.recoverable_denial.enabled` MUST default to `false`. When false, sandbox, permission, and rate-limit denials MUST preserve the existing terminal `ErrSecurity` behavior.

#### Scenario: default behavior unchanged
- **WHEN** the flag is false and a tool is denied
- **THEN** the run terminates with `ErrSecurity` exactly as before and the tool is not executed

### Requirement: Denied calls MUST become bounded tool outcomes when enabled
When the flag is true, a policy-denied call MUST NOT execute. It MUST produce a `ToolCallOutcome` with `Class=ErrSecurity`, `Retryable=true`, `Details.recoverable_policy_denial=true`, and the original stable `reason_code`. The run MUST continue to the next model step.

#### Scenario: permission denial
- **WHEN** the model requests a tool denied by permission policy
- **THEN** the tool is not invoked and the next model step receives an `ErrSecurity` outcome with `reason_code=security.permission_denied`

#### Scenario: rate-limit denial
- **WHEN** a tool exceeds its rate limit
- **THEN** the call is denied as a recoverable outcome and the run continues

### Requirement: Run and Stream MUST remain equivalent
The recoverable denial result, tool-call summaries, and timeline reason MUST be identical for Run and Stream. Streaming pre-checks MUST NOT consume rate-limit budget twice.

#### Scenario: parity
- **WHEN** the same denied call is executed through Run and Stream
- **THEN** both produce the same denied outcome and the rate limiter is consumed once per attempted call

### Requirement: Denial routing MUST preserve authorization and diagnostics
Denial MUST still be recorded as `Decision=deny`. Timeline MUST record `security.policy_denied_recoverable`, and `tool.dispatch.completed` MUST expose an additive `recoverable_denials` count. No new terminal state or failure family is introduced; loops remain bounded by existing iteration and tool-call budgets.

#### Scenario: audit
- **WHEN** a recoverable denial occurs
- **THEN** the denial decision, reason code, and recoverable flag are observable, and the tool execution count remains zero

#### Scenario: all calls denied
- **WHEN** every call in an iteration is denied
- **THEN** the dispatcher is not started and the denied outcomes are returned
