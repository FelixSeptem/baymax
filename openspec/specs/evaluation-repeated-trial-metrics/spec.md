# evaluation-repeated-trial-metrics Specification

## Purpose

Provide versioned, offline repeated-trial evaluation statistics so hosts can distinguish stable success from incidental success. The capability covers `Pass@k`, `Pass^k`, Wilson intervals, paired McNemar comparison, and per-success cost while keeping missing evidence explicitly unavailable instead of treating it as zero.

## Requirements

### Requirement: Repeated-trial metrics MUST be versioned and deterministic
`runtime/evalcontract` MUST expose a pure `eval_trial_metrics.v1` contract over bounded trial observations keyed by `(item_id, trial)`. The same observations in any input order MUST produce the same normalized result and SHA-256 digest.

#### Scenario: deterministic normalization
- **WHEN** the same trials are supplied in a different order
- **THEN** the result, item ordering and digest are identical

#### Scenario: duplicate or malformed trial
- **WHEN** a `(item_id, trial)` key repeats, the version is unknown, or an outcome is not `pass`/`fail`/`missing`
- **THEN** normalization fails with a stable `trial_metrics_*` error and no partial result is returned

### Requirement: Pass@k and Pass^k MUST require complete evidence
For each item with `n` observed trials and `c` successes, `Pass@k` MUST be `1 - C(n-c, k) / C(n, k)` and `Pass^k` MUST be `C(c, k) / C(n, k)` when `n >= k`. When any item has fewer than `k` observed trials, the aggregate value MUST be `insufficient-evidence` with a `nil` value.

#### Scenario: complete evidence
- **WHEN** every item has at least `k` observed trials
- **THEN** per-item and macro-averaged `Pass@k` / `Pass^k` are reported

#### Scenario: incomplete evidence
- **WHEN** an item has fewer than `k` observed trials
- **THEN** that item and the aggregate are `insufficient-evidence` and no numeric value is returned

### Requirement: Missing evidence MUST NOT be converted to zero
A `missing` outcome MUST be counted separately and MUST NOT enter the pass-rate denominator or be treated as a failure. A missing cost MUST make the cost dimension `insufficient-evidence`; a real zero cost MUST remain representable as `0`.

#### Scenario: missing outcome
- **WHEN** some trials have `missing` outcomes
- **THEN** they are reported in `missing_trials` and excluded from the pass rate

#### Scenario: missing versus zero cost
- **WHEN** one trial omits cost and another records `0`
- **THEN** the omitted trial yields `insufficient-evidence` while the zero cost remains a recorded `0`

### Requirement: Aggregate pass rate MUST expose a Wilson interval
When observed trials are non-empty, the contract MUST return the pass rate with a Wilson score interval using the configured positive `z` (default `1.96`), clamped to `[0,1]`.

#### Scenario: interval boundaries
- **WHEN** all observed trials pass or all fail
- **THEN** the interval remains inside `[0,1]` and includes the observed rate

### Requirement: Per-success cost MUST be explicit about evidence
The contract MUST report total recorded cost, successful trials, missing cost count, and cost per successful trial. Cost per success MUST be `nil` whenever any cost is missing or no trial succeeded.

#### Scenario: complete cost evidence
- **WHEN** every trial records a non-negative cost and at least one trial passes
- **THEN** `cost_per_success_micros` equals total recorded cost divided by successful trials

#### Scenario: incomplete cost evidence
- **WHEN** any trial omits cost or no trial passes
- **THEN** `cost_per_success_micros` is `nil` and the dimension is `insufficient-evidence`

### Requirement: Paired comparison MUST use McNemar semantics
`ComparePairedTrials` MUST pair baseline and candidate outcomes by `(item_id, trial)`, count concordant and discordant pairs, and report the continuity-corrected chi-square plus the exact two-sided binomial p-value. Missing pairs MUST yield `insufficient-evidence` rather than being counted as agreement or disagreement.

#### Scenario: candidate better
- **WHEN** candidate-only passes significantly exceed baseline-only passes
- **THEN** the result direction is `candidate_better` and `p < alpha`

#### Scenario: no difference
- **WHEN** discordant counts are balanced or not significant
- **THEN** the result direction is `no_difference`

#### Scenario: missing pair
- **WHEN** any pair has a `missing` outcome on either side
- **THEN** the comparison is `insufficient-evidence`

### Requirement: Trial metrics MUST remain offline and non-authorizing
The contract MUST NOT perform I/O, call providers or tools, write diagnostics, or activate candidate assets. Its output is advisory evidence for hosts and does not authorize any runtime change.

#### Scenario: no side effects
- **WHEN** metrics or paired comparison are computed
- **THEN** no external state is read or written and no runtime configuration changes
