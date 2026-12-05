# Mainline Contract Test Index

The [owner evidence index](owner-evidence-index.md) is the canonical structured
owner-to-specification, test, replay, gate and public-documentation map for its
explicitly enrolled semantics; this page remains the broader contract index.

> Host admission provenance：`core/types/host_resume_admission_test.go`、`core/runner/host_resume_provenance_test.go` 覆盖原始 admission/policy/source-scope 漂移及跨进程重开恢复；`tool/diagnosticsreplay/host_resume_admission*` 保留只读 conformance，统一门禁为 `scripts/check-host-resume-admission-contract.ps1/.sh`。

## Model surface and bounded host context

`context/hostprojection/resolver_test.go` pins exact role/content/aggregate byte limits and all-or-nothing rejection; `context/assembler/host_projection_test.go` verifies oversize material cannot be injected, while `orchestration/teams/continuation_test.go` retains Run/Stream, deadline and owner-resume coverage with valid material. `model/conformance/request_projection_test.go` validates explicit three-slot model-surface facts, defaults, overflow/privacy and stable drift/parity; `tool/diagnosticsreplay/request_projection_test.go` pins deterministic fixture replay and expected/observed drift. The provider audit fixture is `tool/diagnosticsreplay/testdata/model_request_projection.v1.json`; gates are `scripts/check-host-context-assembly-handoff-contract.ps1/.sh` and `scripts/check-provider-request-projection-contract.ps1/.sh`.

## Execution graph topology projection

`orchestration/graph` validates bounded source-neutral topology and deterministic projection without owning execution, persistence, restore or terminal state. Workflow, team and composer child adapters retain their owner-specific execution and digest semantics. Positive, negative and projection parity cases live in `orchestration/graph/*_test.go` and the three owner projection test files; `scripts/check-execution-graph-contract.sh/.ps1` runs the focused contract gate and is wired into the standard quality gate.

## Durable native continuation restore

Direct continuation evidence is implemented by `core/runner/native_continuation*_test.go`, including independent OS-process reopen/restore/duplicate for all three pause reasons and Run/Stream, and by checkpoint store conformance tests in `core/checkpoint`. Workflow-first graph continuation is independently covered by `orchestration/workflow/continuation_test.go`: FileStore sequential reopen, new-Engine source restore, exact duplicate/concurrent conflict convergence, graph/binding/budget/expiry rejection, successor lineage, cancellation terminal evidence, Run/Stream parity, and no legacy checkpoint-store reconstruction. `tool/diagnosticsreplay/workflow_continuation*_test.go` validates only reference fixtures; `scripts/check-workflow-continuation-contract.sh/.ps1` enforce the same source/replay ownership boundary and run from the quality gate. Child/fanout has separate Composer continuation evidence and owner binding; team/mailbox/planbridge resumed remain unsupported and are rejected before activation. Replay fixtures are read-only and are not a substitute for source-process restore tests.

Team parallel/vote continuation is covered by `orchestration/teams/continuation_test.go`: normalized policy digest binding, settled participant/vote provenance, FileStore fresh-process restore, duplicate claims, repeated-pause lineage, Run/Stream parity, and fail-closed policy/provenance validation. `scripts/check-team-continuation-contract.sh/.ps1` is the dedicated gate. The supported profile remains explicit File owner + same-host/single-writer/sequential reopen; memory/unconfigured stores and ambiguous in-flight members remain unsupported or recovery-required. Team evidence does not promote child, workflow, mailbox, or resumed-plan capabilities.

## Declared long-running tool resume

`long-running-tool-resume-capability-negotiation` keeps the existing `dynamic_action_resume.v1` and `native_continuation.v1` semantics but requires a tool to opt in explicitly. A tool returning `Resumable=true` MUST implement `types.ToolResumeDeclarer`; `tool/local.Dispatcher` calls `types.NegotiateToolResume` at the result boundary and converts undeclared, invalid or mismatched-boundary results into a typed tool failure with `reason_code=tool_resume_unsupported`, clearing the pending action so no pause or checkpoint is written. `effect_key` is a host idempotency hint only; exactly-once is not claimed. Completed outcomes still come from existing checkpoint material and are not re-executed.

Evidence: `core/types/tool_resume_test.go` (spec validation, negotiation matrix, bounded reference fields), `tool/local/registry_resume_test.go` (declared admission, fail-closed outcomes), `core/runner/tool_resume_test.go` (Run does not pause on an undeclared tool), and the existing `core/runner/native_continuation_process_test.go` (completed tool not re-executed, Run/Stream parity). The focused command is `go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`.

## Event wakeup session affinity routing

`orchestration/wakeuprouting` turns a bounded external event into a deterministic session/thread routing key, resolves the owning instance through `instanceregistry` affinity plus liveness, and returns an `AdmissionIntent` for the host. It is read-only: no register/bind, no admission submission, no handler execution, no acknowledgement and no cursor write. Unbound sessions, missing owners and backend failures fail closed (`ErrNoAffinity`, `ErrAffinityLost`, `ErrAffinityUnavailable`) and never fall back to an arbitrary live instance. `IdempotencyKey` is derived from source/event/session/thread; the host still owns CAS deduplication, admission and business commit.

Evidence: `orchestration/wakeuprouting/routing_test.go` (deterministic intent, thread identity, fail-closed matrix, dead owner, bounds, MemoryRegistry end-to-end, read-only calls). Offline example: `go run ./examples/event-wakeup-routing` (bound/unbound plans and `wakeup.side_effects none`). Focused test: `go test ./orchestration/wakeuprouting/... -count=1`.

## Bounded proactive trigger loop

`orchestration/proactivedriver` composes the wakeup planner with injected admission and execution ports for a single-worker host loop. Each idempotency key gets at most one admission attempt per process; non-fresh keys are skipped, planner errors leave the ledger untouched, rejected admissions never execute, and an exhausted process-local window budget returns `ErrBudgetExhausted` before a trigger is consumed. It owns no queue, dispatcher, terminal state, cursor or checkpoint, and `MemoryLedger` is process-local only.

Evidence: `orchestration/proactivedriver/driver_test.go` (execute/dedupe, rejected, planner error, invalid intent, budget, executor error, admission duplicate, unknown outcome, idle run, constructor validation). Offline example: `go run ./examples/proactive-driver` (bound execution, unbound `no_affinity`, `driver.side_effects dispatcher=none`). Focused test: `go test ./orchestration/proactivedriver/... -count=1`.

## Outbound notification delivery port

`orchestration/outbounddelivery` 提供 reference-only `Descriptor` 与 `DeliverySink`，`WebhookSink` 是参考实现：2xx 送达，408/429/5xx 与网络错误在 `MaxAttempts` 内有界重试，其他状态终态失败；每次尝试设置 `Idempotency-Key`，错误与日志通过 `Redacted`/`RedactedTarget` 脱敏。包内无投递账本或跨调用去重，不承诺 exactly-once；scheduler terminal 与 mailbox ack 不等于送达。

Evidence: `orchestration/outbounddelivery/descriptor_test.go` 与 `webhook_test.go`（字段边界、channel/target 校验、送达/重试/终态/网络/ctx 分类、HTTP 前校验、错误脱敏、默认配置）。Offline example: `go run ./examples/outbound-delivery`（`outcome=delivered`、`outcome=terminal`、`notification_service=none`）。Focused test: `go test ./orchestration/outbounddelivery/... -count=1`。

## Host resume admission revalidation

`host_resume_admission.v1` opt-in guard 已在 source runner 接线；默认关闭，nil verifier fail-closed。公开 API、limits、错误与恢复范围见 [指南](guides/host-resume-admission.md)。以下文件是实际验收入口，完整代码门禁状态以 change verification.md 为准。

| Spec requirement | Positive / negative / boundary evidence | Integration / replay / gate |
| --- | --- | --- |
| Trusted bounded host bindings | `core/types/host_resume_admission_test.go`: Bounds、Drift、SnapshotDetached | trusted paused fixture 与 binding mismatch；256/128-byte 与 envelope 边界 |
| Current authority before source commit | `core/runner/host_resume_admission_test.go`: RejectionPreservesCheckpointAndKey、NilPanicAndCanceledContextFailClosed | `TestHostResumeNativeSourceGuardAndResponseBarrier`；`TestHostResumeBusinessEffectStillRequiresCAS` |
| Source commit race rechecks | RechecksSourceAfterCallback、ConcurrentCallbacksCommitOnce、NextPendingActionIsNewGeneration | barrier 双 confirm、cancel/expiry/replacement/context，Run/Stream iteration 1→2→3；race 门禁 |
| Full duplicate and result-read boundaries | DuplicateRequiresFullIdentity、InFlightIsNotEmptySuccess，guard 启用/关闭 | Host 不同 message source duplicate，独立结果读取授权，verifier/effect 不重复 |
| Live continuation versus metadata recovery | CancellationAuthorityAndRestartScope，新 Engine unknown 且无调用 | `integration/host_resume_admission_test.go`；既有 planbridge unsupported 测试继续有效 |
| Source events and offline conformance | `core/runner/dynamic_action_resume_test.go` 的 resolved/canceled event suite；guard rejection 无新事件 | `TestHostResumeReplayGoldenAndDrift`、14-case golden/invalid fixtures 与 ownership test |

`scripts/check-host-resume-admission-contract.sh/.ps1` 已接入 quality/contributioncheck，验证 native/Host/replay/example、故意 drift 的 exit=1 与 `host_resume.replay_drift`。示例 [host-resume-admission](../examples/host-resume-admission/README.md) 使用真实 runner 产生 markers。完整代码门禁、两平台实际执行项与未执行原因记录在 change verification.md；文档同步门禁不代替运行时 conformance。

## Native execution event adapter

`native_execution_event.v1` opt-in observer/projector 保留原生执行事实；RuntimeRecorder 单写、source terminal/ordering/identity 和业务 commit gate 均保留各自 owner。无 env/file/hot-update 键或 QueryRuns 字段。Source 接线、limits、迁移/回滚见 [adapter 合同](../host/eventadapter/README.md) 与 [集成指南](guides/integration.md)。

| Spec requirement | Positive / boundary / negative evidence | Integration / replay / gate |
| --- | --- | --- |
| Actual source projection; no fabricated outcome | `core/types/native_execution_event_test.go`: mapper baseline, immutable snapshot, source profiles, Run/Session mismatch | `TestNativeExecutionRealRunnerLifecycle`, `TestNativeExecutionComposerChildSources` |
| Capability/identity restrictions | Shared TraceID/fallback/sequence=0 baseline; unsupported source/cursor admission | Fixture shared-identity/repeated callbacks; observer serial snapshot; ownership gate |
| Source-owned Realtime binding | `TestNativeExecutionRealtimeBinding`, `TestNativeExecutionRealtimeMetadataLimits`: overlap/gap/expired/source/correlation/UTF-8/size | Versioned Realtime overlap/gap/expired fixtures |
| Bounded isolated host references/snapshots | Exact byte/item bounds, strict allowlist/type/UTF-8, nested mutation, large integer, cyclic/non-JSON input; `TestNativeExecutionRejectsCustomSerializationBeforeInvocation` | Reference/event overflow and source conflict fixtures |
| Independent bounded delivery failure | `host/eventadapter/observer_test.go`: deadline, error-after-write, first failure, context/Close, concurrent/reentrant, reference/counter bounds | `TestNativeExecutionObservationFailureDoesNotChangeSource`: independent RuntimeRecorder fan-out and terminal failure/disconnect |
| Pause/resolution/terminal distinctions | `TestNativeExecutionTerminalUsesNativeOutcome`, pause incomplete status | `TestNativeExecutionDynamicActionResume`: Run/Stream confirm/deny/timeout/duplicate; pause-as-terminal negative fixture |
| Offline conformance / parity | `tool/diagnosticsreplay/native_execution_event_test.go`: deterministic replay; mutated/invalid fixture rejection; terminal/resolution/correlation/failure/receipt drift; semantic delta/nested business drift | `tool/diagnosticsreplay/testdata/native_execution_event.v1.json`; true Run/Stream transcript parity; `examples/native-execution-events` smoke |

Dedicated gates: `scripts/check-native-execution-event-contract.sh/.ps1`, wired into both quality gates. Both run the same focused positive/negative suites, source-ownership scan and offline example markers. `tool/contributioncheck/native_execution_event_boundary_test.go` parses implementation AST and verifies forbidden dependency, global state, worker/channel and execution/diagnostic ownership mutations are rejected. Replay uses no live model/tool/network/application sink/business writes. Parity verifies mapped direct IDs before normalization; only known fragment-only model callbacks attached to an observed model step with matching correlation, capabilities and host references are removed. Error, clarification, metadata, unknown delta and nested business values remain comparison facts. Generated references are normalized only at schema-owned envelope/payload/terminal-outcome/checkpoint locations; no arbitrary host-reference normalization.

## Scenario agent simulation and completion verification (archived 150)

- Owner: `integration/scenariosimulation` is offline test support only; existing runner, completion safe-point, business host, and `observability/event.RuntimeRecorder` remain authoritative.
- Contract: versioned `scenario.v1` profiles and bounded `run_result.v1` projections; execution, evidence, business outcome, and admission are independent verdicts with `indeterminate` for missing facts.
- Boundary: no live provider/network/Git/workspace/hosted state, production executor, raw transcript/body/credentials, parallel event queue, terminal machine, or diagnostics writer.
- Focused tests: `integration/scenariosimulation/contract_test.go`, `integration/scenariosimulation/replay_test.go`, `integration/scenariosimulation/builder_test.go`.
- Dedicated gates: `scripts/check-scenario-simulation-contract.sh` / `scripts/check-scenario-simulation-contract.ps1`; both are wired into their quality-gate entrypoints.

## Action capability risk, idempotency, and evidence audit (archived 147)

- Owner: source facts remain with Action Gate, tool lifecycle, Policy/Sandbox, Action timeline and `observability/event.RuntimeRecorder`; the offline adapter is `tool/diagnosticsreplay/action_capability_audit.go`.
- Contract: `action_capability_audit.v1`; host-admitted bounded descriptor plus reference-only intent/issued/confirmed and Preview/Approve/Commit/Verify evidence.
- OpenSpec delta: `openspec/changes/archive/147-establish-action-capability-risk-idempotency-evidence-audit/specs/action-capability-risk-idempotency-evidence-audit/spec.md`.
- Coverage: canonical metadata digest/order, explicit unknown metadata, strict JSON duplicate/unknown-field rejection, 1 MiB/field/retry/timeout bounds, privacy, evidence sufficiency and attempt/correlation matching, high-risk stage status/scope, approval scope, declared/observed drift, historical no-extension compatibility, and Run/Stream semantic parity independent of reference IDs.
- Boundary: no Tool/MCP/Provider/network/registry/filesystem/credential/clock invocation; no `RuntimeRecorder`, `RunRecord`, runtime configuration, policy or business-outcome write; no registry, queue, hosted store, automatic compensation or second terminal state machine.
- Focused tests: `tool/diagnosticsreplay/action_capability_audit_test.go::TestReplayActionCapabilityAuditNormalizesCompleteReadAction`, `tool/diagnosticsreplay/action_capability_audit_fixture_test.go::TestReplayActionCapabilityAuditFixtureIsBoundedDeterministicAndCovered`, `tool/contributioncheck/action_capability_audit_boundary_test.go::TestActionCapabilityAuditRemainsOfflineAndLibraryFirst`.
- Dedicated gates: `scripts/check-action-capability-audit-contract.sh` / `scripts/check-action-capability-audit-contract.ps1`.
- Capability asset provenance and release rollback audit: `tool/diagnosticsreplay` provides bounded `capability_asset_provenance.v1` normalization, drift/withdrawal/replacement findings, privacy boundaries, replay idempotency, and Run/Stream parity. Dedicated gates: `scripts/check-capability-asset-provenance-contract.sh` / `scripts/check-capability-asset-provenance-contract.ps1`.

## Tool schema pressure and selection audit (archived 146)

- Owner: `tool/schemaaudit`; diagnostics adapter: `tool/diagnosticsreplay/schema_audit.go`.
- Contract: `tool_schema_pressure_selection_audit.v1`; mandatory synthetic gold sets plus optional advisory corpus metadata.
- Coverage: canonical digest/order, bounded schema facts, pressure levels and budgets, full/capability/priority/source/fixture strategies, precision/recall/F1/expected-hit/forbidden-hit/fallback coverage, conclusion rules, replay idempotency and Run/Stream parity.
- Boundary: no provider SDK/tokenizer, model call, network/download, credential, registry mutation, runtime selector/router, `ModelRequest` wiring, raw schema/prompt/output/tool-result persistence, or examples behavior change.
- Focused tests: `go test ./tool/schemaaudit ./tool/diagnosticsreplay`.
- Dedicated gates: `scripts/check-tool-schema-audit-contract.sh` / `scripts/check-tool-schema-audit-contract.ps1`.

更新时间：2026-10-10

## 目标

提供主干流程与契约测试用例的一一映射，作为质量门禁核对入口。

mailbox unified coordination contract 已作为主线（sync/async/delayed/query）；完成 mailbox canonical entry consolidation 后仅保留 mailbox canonical 调用入口。

状态口径说明：
- 本索引收录已交付的 contract suites 及其 dedicated gate；是否已接入标准质量门禁必须在对应条目中明确说明。
- 在研提案仅在对应 suite 和 dedicated gate 已交付后进入本索引；其余状态以 `docs/development-roadmap.md` 与 `openspec list --json` 为准。

归档 165（`establish-host-context-assembly-handoff-contract`）已交付 dedicated contract evidence：`context/hostprojection` 的 descriptor bounds/digest/capability/resolver tests，`context/assembler` 的 validation-before-journal、handoff correlation、privacy 和 current-authorization restore tests，`core/runner` 的真实 Run/Stream + fake tool 在两轮 assembly 下的 normalized projection/handoff lifecycle/bounded rejection parity、等价 legal handoff 的 explicit restore parity 和 revoked-source fail-closed evidence，以及 incomplete/saturated `budget_projection.v1` 在 existing context-pressure/compaction 下不发生写回或终态改变的 tests。`tool/diagnosticsreplay` 的十例 reference-only fixture 覆盖 malformed/bounds/privacy/authorization/reference/digest/capability/plan/restore/Run-Stream/side-effect drift；离线 example smoke 为 `go test ./examples/host-context-assembly -run TestOfflineExampleEmitsContractMarkers -count=1`。已交付的双平台 blocking gate 为 `scripts/check-host-context-assembly-handoff-contract.ps1` 与 `.sh`：均调用 projection/privacy、Run/Stream/budget/handoff/restore、replay、example 和 ownership suites；Go 不可用时显式报 `unavailable` 并失败。两个 gate 已静态接入标准 quality path，且 contribution test 断言此接线；完整的质量验证与平台限制说明见归档 [verification record](../openspec/changes/archive/165-establish-host-context-assembly-handoff-contract/verification.md)。

## 索引

### Dynamic action pause/resume（当前 change）

- Owner：`core/runner` 拥有 Runner pause/checkpoint/resume correlation；Application/adapter 拥有 PendingAction payload、授权和 executor；`host` 只拥有 command admission。
- Contract：`dynamic_action_resume.v1`；Run/Stream 在同一 `run_id` 上保持语义等价，拒绝 stale/mismatch/terminal resume，重复 idempotency key 不重复执行。
- Focused tests：`core/types/dynamic_action_resume_test.go`、`core/runner/dynamic_action_resume_test.go`、`runtime/diagnostics/store_test.go::TestRunRecordDynamicActionFieldsAreAdditiveAndBounded`、`tool/diagnosticsreplay/dynamic_action_resume_test.go`。
- Example：`examples/dynamic-action-resume`；只输出 opaque token/checkpoint facts，不输出业务 PendingAction body。

| 主干流程| 正向场景 | 异常/降级场景 |
| ---| --- | --- |
| Runtime Failure Taxonomy / Terminal Outcome| `core/types/terminal_outcome_test.go::TestTerminalOutcomeValidateAcceptsCompletedSuccess`、`core/runner/runner_test.go::TestRunNormalCompletionAndEvents`、`observability/event/runtime_recorder_test.go::TestRuntimeRecorderParsesAdditiveTerminalOutcomeProjection` | `core/runner/runner_test.go::TestStreamFailFastWithErrModel`、`model/openai/client_test.go::TestStreamClassifiesPreAndPostStartDecoderErrors`、`core/types/terminal_outcome_test.go::TestTerminalOutcomeArbiterFirstTerminalWinsAndRecordsConflict` |
| Run| `core/runner/runner_test.go::TestRunNormalCompletionAndEvents` | `core/runner/runner_test.go::TestRunTimeoutAbort` |
| Evaluation Corpus/Badcase/Experiment| `runtime/evalcontract/contract_test.go::TestNormalizeCorpusDeterministicAndSorted`, `tool/diagnosticsreplay/eval_contract_test.go::TestEvalContractFixtureSuccessAndLegacyShape` | `runtime/evalcontract/contract_test.go::TestCompareExperimentsIdempotentAndConflict`, `tool/diagnosticsreplay/eval_contract_test.go::TestEvalContractFixtureDriftClassification` |
| Repeated-Trial Metrics (`eval_trial_metrics.v1`)| `runtime/evalcontract/trial_metrics_test.go::TestBuildTrialMetricsPassAtKAndCost`, `TestBuildTrialMetricsKOnePerItem`, `TestComparePairedTrialsCandidateBetter`, `TestComparePairedTrialsBaselineBetterAndNoDifference`, `TestWilsonIntervalBounds` | `TestBuildTrialMetricsInsufficientObservationsAndMissingOutcome`, `TestBuildTrialMetricsZeroCostIsNotMissing`, `TestBuildTrialMetricsDeterministicAndDuplicateRejected`, `TestBuildTrialMetricsRejectsMalformedEvidence`, `TestComparePairedTrialsMissingPairIsInsufficient`, `TestComparePairedTrialsDeterministicAndRejectsMalformed`。验证命令：`go test ./runtime/evalcontract -count=1`。 |
| Failure-Trajectory Regression Samples (`eval_regression_sample.v1`)| `runtime/evalcontract/regression_sample_test.go::TestBuildRegressionSamplesNewDuplicateAndRejected`, `TestBuildRegressionSamplesFirstErrorAndEvidence`, `tool/diagnosticsreplay/regression_sample_test.go::TestRegressionSampleFixtureSuccess` | `TestBuildRegressionSamplesExistingSignatureAndDeterminism`, `TestBuildRegressionSamplesRejectsMalformedEvidence`, `TestRegressionSampleFixtureDriftClassification`。验证命令：`go test ./runtime/evalcontract ./tool/diagnosticsreplay -run RegressionSample -count=1`。 |
| Tool ACI (`tool_aci_contract.v1`)| `tool/aci/aci_test.go::TestRenderToolDescriptionOrderAndDigest`, `TestEnforceTruncationStrategies`, `TestCheckParameterFidelity` | `TestRenderToolDescriptionRejectsBadInput`, `TestEnforceTruncationBoundariesAndReference`, `TestCheckParameterFidelityRejectsInvalidSchema`。验证命令：`go test ./tool/aci -count=1`。 |
| Bounded Harness Candidate Comparison (`candidate_experiment.v1` / `candidate_comparison.v1`)| `runtime/evalcontract/candidate_comparison_test.go::TestNormalizeCandidateExperimentDeterministicAndSorted`, `TestNormalizeCandidateExperimentDoesNotMutateInput`, `TestCompareCandidateIdentityCoversConfiguration`, `TestAdmitCandidateAndSelectKeepsBaselineEligible`, `TestBuildCandidateComparisonSeparatesSelectionScoringAndCost`, `TestBuildCandidateComparisonRetainsAttemptEvidence`, `TestBuildCandidateComparisonCountsRetryAttempts`, `TestBuildCandidateComparisonAllowsConservativeBaselineSelection`, `TestBuildCandidateComparisonZeroQualityIsAvailable` | `TestBuildCandidateComparisonBoundaryValidation`, `TestBuildCandidateComparisonMissingCostAndCommittedSelection`, `TestBuildCandidateComparisonPartiallyAccountedRuns`; `tool/diagnosticsreplay/candidate_comparison_test.go::TestCandidateComparisonReplayFixtureFile`, `TestCandidateComparisonReplayRejectsEmptyErrorClassification`, `TestCandidateComparisonReplayRejectsOutcomeAndCostDrift`, `TestCandidateComparisonReplayRejectsDriftAndPreservesLegacy`, `TestCandidateComparisonReplayGateFixture`. Seven `tool/diagnosticsreplay/testdata/candidate_comparison_*.v1.json` fixtures cover success, identity drift, scope rejection, isolation unavailable, scoring unavailable, incomplete cost, and baseline selection. `scripts/check-candidate-comparison-contract.sh/.ps1` validates replay-only ownership and supports an intentionally drifted external fixture for negative gate verification. Selection precedes scoring; nullable evidence, attempt/retry accounting, replay idempotency, legacy compatibility, and review-only outputs are covered. |
| Eval Continuity Comparison / Replay (`eval_continuity_comparison.v1`)| `runtime/evalcontract/continuity_test.go::TestNormalizeContinuityProjectionSortsAndRejectsBodies`, `runtime/evalcontract/continuity_adapters_test.go::TestContinuityProjectionFromHandoffIsReferenceOnly`, `runtime/evalcontract/continuity_adapters_test.go::TestContinuityProjectionFromSnapshotPreservesManifestReference` | `runtime/evalcontract/continuity_test.go::TestCompareContinuityDetectsAxisDriftAndDuplicate`, `tool/diagnosticsreplay/continuity_test.go::TestReplayContractContinuityFixtureFile`, `scripts/check-eval-continuity-comparison-contract.ps1/.sh` |
| Candidate Comparison Numeric / Attempt Consistency | `runtime/evalcontract/candidate_comparison_test.go::TestBuildCandidateComparisonRejectsAxisOverflow` includes a valid maximum-int64 boundary | The same test rejects quality overflow/underflow and latency overflow; `TestBuildCandidateComparisonRejectsContradictoryAttemptStatus` rejects conflicting run/ledger statuses. Both run in `scripts/check-candidate-comparison-contract.sh/.ps1`. |
| Stream| `core/runner/runner_test.go::TestStreamForwardsDelta` | `core/runner/runner_test.go::TestStreamFailFastWithErrModel` |
| Runtime Steering / Follow-up Input| `core/runner/runtime_input_test.go::TestActiveRunRuntimeInputSteeringDrainsOnlyAtSafePoint`、`core/runner/runtime_input_parity_test.go::TestRuntimeInputRunStreamSafePointAndPromotionParity`、`host/runtime_input_contract_test.go::TestConnectionRuntimeInputAdmissionFactsRemainCorrelatedAndBounded` | `core/runner/runtime_input_parity_test.go::TestRuntimeInputCancelAndTerminalPrecedenceAcrossRunAndStream`、`host/runtime_input_contract_test.go::TestConnectionRuntimeInputAuthorizationAndCapabilityRejectionPrecedeSourceAdmission`、`tool/diagnosticsreplay/host_transcript_test.go::TestHostTranscriptFixtureRejectsParityDrift` |
| Tool Loop| `core/runner/runner_test.go::TestRunToolLoopSuccess` | `core/runner/runner_test.go::TestRunToolFailurePolicy` |
| Context Stage2| `core/runner/runner_test.go::TestRunContextStage2BestEffortKeepsModelPath` | `core/runner/runner_test.go::TestStreamContextStage2FailFastStopsBeforeModel` |
| Context Stage2 Agentic Routing| `core/runner/runner_test.go::TestContextStage2AgenticRoutingRunAndStreamSemanticEquivalent` | `core/runner/runner_test.go::TestContextStage2AgenticRoutingFallbackRunAndStreamSemanticEquivalent` |
| Context Pressure| `core/runner/runner_test.go::TestRunAndStreamContextPressureSemanticsEquivalent` | `context/assembler/assembler_test.go::TestAssemblerContextPressureEmergencyRejectsLowPriorityStage2` |
| Context Pressure Compaction Semantic| `context/assembler/assembler_test.go::TestAssemblerContextPressureSemanticCompactionUsesModelClient` | `context/assembler/assembler_test.go::TestAssemblerContextPressureSemanticCompactionQualityGateBestEffortFallback` |
| Compaction Retention Evidence| `context/assembler/compaction_retention_audit_test.go::TestCompactionRetainsSystemAndProtectedMessages` | `context/assembler/compaction_retention_audit_test.go::TestSemanticCompactionSkipsSystemAndProtectedMessages` |
| Recoverable Policy Denial| `core/runner/security_recoverable_denial_test.go::TestSecurityRecoverablePolicyDenialRunStreamParity` | `core/runner/security_recoverable_denial_test.go::TestSecurityRecoverablePolicyDenialRateLimit` |
| Context Pre-compaction Budget Ladder| `context/assembler/precompaction_test.go::TestPreCompactionBudgetsOversizedToolResult` | `context/assembler/precompaction_test.go::TestPreCompactionProjectsOlderToolResults` |
| Action Gate H2| `core/runner/runner_test.go::TestActionGateAllowPathKeepsToolExecution` | `core/runner/runner_test.go::TestActionGateRunAndStreamTimeoutSemanticsEquivalent` |
| Action Gate H4 Parameter Rules| `core/runner/runner_test.go::TestActionGateParameterRulePriorityOverKeyword` | `core/runner/runner_test.go::TestActionGateParameterRuleRunAndStreamTimeoutSemanticsEquivalent` |
| Security Policy S2| `core/runner/runner_test.go::TestSecurityPolicyContractPermissionAllowAndDeny` | `core/runner/runner_test.go::TestSecurityPolicyContractRateLimitDeny` |
| Security Event S3| `core/runner/runner_test.go::TestSecurityEventContractPermissionDenyTriggersCallback` | `core/runner/runner_test.go::TestSecurityEventContractCallbackFailureDoesNotChangeDenyOutcome` |
| Security Delivery S4| `core/runner/runner_test.go::TestSecurityDeliveryContractRetryBudget` | `core/runner/runner_test.go::TestSecurityDeliveryContractCircuitTransitions` |
| Runner Concurrency Baseline R5| `core/runner/runner_test.go::TestRunBackpressureBlockDiagnosticsAndTimeline` | `core/runner/runner_test.go::TestRunAndStreamCancelPropagationSemanticsEquivalent` |
| Backpressure Drop-Low-Priority R6| `tool/local/registry_test.go::TestDispatcherDropLowPriorityDropsConfiguredLowCalls` | `core/runner/runner_test.go::TestRunBackpressureDropLowPriorityAllDroppedFailsFast` |
| Backpressure Drop-Low-Priority R7| `tool/local/registry_test.go::TestDispatcherDropLowPriorityMarksMCPAndSkillPhase` | `core/runner/runner_test.go::TestRunBackpressureDropLowPriorityMCPAndSkillAllDroppedFailsFast` |
| Action Timeline Cross-Run Trend H16| `runtime/diagnostics/store_test.go::TestStoreTimelineTrendsLastNRunsAndTimeWindow` | `runtime/diagnostics/store_test.go::TestStoreTimelineTrendsIdempotentReplayAndEmptyWindow` |
| Context Stage2 External Observability E2| `runtime/diagnostics/store_test.go::TestStoreContextStage2ExternalTrendsRunStreamSemanticEquivalent` | `runtime/diagnostics/store_test.go::TestStoreContextStage2ExternalTrendsThresholdSignalsAndErrorLayerExtension` |
| Provider Fallback + Context Pressure Token Counter| `core/runner/runner_test.go::TestRunProviderFallbackUsesSelectedTokenCounterForContextPressure` | `core/runner/runner_test.go::TestStreamProviderFallbackUsesSelectedTokenCounterForContextPressure` |
| Provider Token Count Normalization| `model/gemini/client_test.go::TestBuildTokenContentsNormalizesRolesAndKeepsInput` | `model/openai/client_test.go::TestCountTokensReturnsUnsupportedError` |
| Skill Trigger Scoring D1| `skill/loader/loader_test.go::TestCompileSemanticTieBreakUsesHighestPriority` | `skill/loader/loader_test.go::TestCompileDefaultSuppressesLowConfidenceSemanticMatch` |
| Skill Trigger Scoring D2| `skill/loader/loader_test.go::TestCompileLexicalPlusEmbeddingWeightedScore` | `skill/loader/loader_test.go::TestCompileLexicalPlusEmbeddingFallbackReasons` |
| Skill Trigger Scoring D3| `skill/loader/loader_test.go::TestCompileMixedCJKENLexicalTokenization` | `skill/loader/loader_test.go::TestCompileTopKBudgetAndExplicitBypass` |
| Skill Trigger Run/Stream Equivalence D3| `skill/loader/loader_test.go::TestCompileMultilingualBudgetRunAndStreamSemanticEquivalent` | `runtime/config/manager_test.go::TestManagerSkillTriggerLexicalBudgetInvalidReloadRollsBack` |
| Layered Skill Discovery| `skill/loader/loader_layered_test.go::TestDiscoverLayeredAgentsMDInstructionOrder` | `runtime/config/runtime_hooks_middleware_config_test.go::TestRuntimeHooksToolMiddlewareSkillConfigValidationRejectsInvalidValues` |
| Plugin Hook Mount Points| `extension/plugin/bundle_test.go::TestValidateBundleHookPhase` | `extension/plugin/bundle_test.go::TestHookPhasesCanonicalMountPoints` |
| Model-visible Provenance Invariant| `context/hostprojection/provenance_test.go::TestResolveWithProvenanceFailsClosedWhenFactsMissing` | `context/assembler/host_projection_test.go::TestAssemblerRejectsProvenanceMismatchBeforeInjection` |
| Extension lifecycle governance | `extension/governance_test.go::TestAdmissionAllowsValidExtension`, `runtime/config/extension_admission_test.go::TestExtensionAdmissionRunStreamProjectionIsEquivalent` | `extension/executor_test.go::TestExecuteRecoversPanicAndAppliesDenyPolicy`, `extension/lifecycle_test.go::TestGenerationManagerFailedReloadKeepsPreviousGeneration`, `observability/event/runtime_recorder_test.go::TestRuntimeRecorderRecordsExtensionLifecycleFieldsAdditively` |
| External Extension authoring conformance | `extension/authoring_conformance_test.go::TestEvaluateAuthoringCaseUsesGovernanceAndReportsSuccess`, `integration/extensionauthoring/replay_test.go::TestReplayContractExternalExtensionAuthoringFixtures` | `extension/authoring_conformance_test.go::TestEvaluateAuthoringCaseCannotBypassSecurityOwners`, `integration/extensionauthoring/replay_test.go::TestReplayContractExternalExtensionAuthoringRunStreamProjectionParity` |
| External Extension authoring conformance replay/gate | `integration/testdata/diagnostics-replay/external-extension-authoring/v1/*.json` | `scripts/check-external-extension-authoring-conformance.sh`, `scripts/check-external-extension-authoring-conformance.ps1` |
| A2A Delivery/Version Negotiation| `a2a/interop_test.go::TestSSEReconnectAndSubscribeReasons` | `a2a/interop_test.go::TestRunAndStreamSemanticEquivalenceForFallbackAndVersionMismatch` |
| Composed Orchestration| `integration/composed_orchestration_contract_test.go::TestWorkflowA2ARemoteStepRunStreamContract` | `integration/composed_orchestration_contract_test.go::TestComposedA2AAndMCPBoundaryRegression` |
| Teams Mixed Local+Remote| `orchestration/teams/engine_test.go::TestParallelMixedLocalAndRemoteExecution` | `orchestration/teams/engine_test.go::TestMixedCancellationConvergence` |
| Workflow A2A Step| `orchestration/workflow/engine_test.go::TestA2ARetryAndTimeoutSemantics` | `orchestration/workflow/engine_test.go::TestA2ACheckpointResumeSemantics` |
| Composed Remote Failure| `orchestration/teams/engine_test.go::TestRemoteFailureAggregatesAndTimelineReasons` | `orchestration/workflow/engine_test.go::TestA2AFailureStillUsesDispatchReasonNamespace` |
| Composed Config/Reload| `runtime/config/config_test.go::TestTeamsConfigEnvOverridePrecedence` | `runtime/config/manager_test.go::TestManagerWorkflowRemoteInvalidReloadRollsBack` |
| Composed Diagnostics Replay| `runtime/diagnostics/store_test.go::TestStoreRunTeamsAggregateReplayIsIdempotent` | `runtime/diagnostics/store_test.go::TestStoreRunWorkflowAggregateReplayIsIdempotent` |
| Scheduler Crash Takeover| `integration/distributed_subagent_scheduler_contract_test.go::TestWorkerCrashLeaseExpiryTakeover` | `integration/distributed_subagent_scheduler_contract_test.go::TestA2ASchedulerRetryAndErrorLayerNormalization` |
| Scheduler Idempotent Replay| `integration/distributed_subagent_scheduler_contract_test.go::TestSchedulerDuplicateSubmitResultReplayIdempotency` | `runtime/diagnostics/store_test.go::TestStoreRunSchedulerSubagentAggregateReplayIsIdempotent` |
| Scheduler Run/Stream Equivalence| `integration/distributed_subagent_scheduler_contract_test.go::TestSchedulerManagedRunStreamSemanticEquivalence` | `integration/distributed_subagent_scheduler_contract_test.go::TestSchedulerManagedRunStreamSemanticEquivalence` |
| A2A Scheduler Retry| `orchestration/scheduler/a2a_adapter_test.go::TestExecuteClaimWithA2ASuccess` | `orchestration/scheduler/a2a_adapter_test.go::TestExecuteClaimWithA2ASubmitTransportErrorIsRetryable` |
| Scheduler Recovery Takeover| `integration/scheduler_recovery_contract_test.go::TestSchedulerRecoveryCrashLeaseExpiryTakeover` | `integration/scheduler_recovery_contract_test.go::TestSchedulerRecoveryTimelineCorrelationRequiredFields` |
| Scheduler Recovery Idempotency| `integration/scheduler_recovery_contract_test.go::TestSchedulerRecoveryDuplicateSubmitCommitIdempotency` | `runtime/diagnostics/store_test.go::TestStoreRunSchedulerSubagentAggregateReplayIsIdempotent` |
| Scheduler Recovery Run/Stream| `integration/scheduler_recovery_contract_test.go::TestSchedulerRecoveryRunStreamSemanticEquivalence` | `integration/scheduler_recovery_contract_test.go::TestSchedulerRecoveryRunStreamSemanticEquivalence` |
| Durable Attempt Workspace / Completion Replay| `tool/diagnosticsreplay/durable_attempt_workspace_binding_test.go::TestParseDurableAttemptWorkspaceBindingFixture`, `tool/diagnosticsreplay/completion_safe_point_ownership_test.go::TestParseCompletionSafePointOwnershipFixture` | `tool/diagnosticsreplay/durable_attempt_workspace_binding_test.go::TestEvaluateDurableAttemptWorkspaceBindingClassifiesObservedDrift`, `tool/diagnosticsreplay/completion_safe_point_ownership_test.go::TestParseCompletionSafePointOwnershipFixtureRejectsParityDrift` |
| Composer Run/Stream Equivalence| `integration/composer_contract_test.go::TestComposerContractRunStreamSemanticEquivalence` | `orchestration/composer/composer_test.go::TestComposerSchedulerReloadAppliesOnNextAttemptOnly` |
| Composer Scheduler Fallback| `integration/composer_contract_test.go::TestComposerContractSchedulerFallbackToMemory` | `integration/composer_contract_test.go::TestComposerContractSchedulerFallbackToMemory` |
| Composer Child Replay Idempotency| `integration/composer_contract_test.go::TestComposerContractTakeoverReplayIdempotency` | `orchestration/composer/composer_test.go::TestComposerGuardrailFailFastEmitsBudgetRejectAndSummary` |
| Composer Recovery Cross-Session| `integration/composer_recovery_contract_test.go::TestComposerRecoveryCrossSessionResumeSuccess` | `orchestration/composer/recovery_store_test.go::TestFileRecoveryStoreRoundTripAndDuplicateLoad` |
| Composer Recovery Replay Idempotency| `integration/composer_recovery_contract_test.go::TestComposerRecoveryReplayIdempotent` | `runtime/diagnostics/store_test.go::TestStoreRunRecoveryAggregateReplayIsIdempotent` |
| Composer Recovery Conflict Fail-Fast| `integration/composer_recovery_contract_test.go::TestComposerRecoveryConflictFailFast` | `orchestration/composer/recovery_store_test.go::TestFileRecoveryStoreCorruptSnapshotFailsFast` |
| Scheduler QoS Fairness| `integration/scheduler_qos_contract_test.go::TestSchedulerQoSPriorityFairnessAndAntiStarvation` | `integration/scheduler_qos_contract_test.go::TestSchedulerQoSPriorityFairnessAndAntiStarvation` |
| Scheduler QoS Backoff And DLQ| `integration/scheduler_qos_contract_test.go::TestSchedulerQoSRetryBackoffDeadLetterAndReplayIdempotency` | `integration/scheduler_qos_contract_test.go::TestSchedulerQoSRetryBackoffDeadLetterAndReplayIdempotency` |
| Scheduler QoS Run/Stream Equivalence| `integration/scheduler_qos_contract_test.go::TestSchedulerQoSRunStreamSemanticEquivalence` | `integration/scheduler_qos_contract_test.go::TestSchedulerQoSRunStreamSemanticEquivalence` |
| Sync Invocation Coverage| `integration/sync_invocation_contract_test.go::TestSyncInvocationContractWorkflowTeamsSchedulerComposerConsistency` | `integration/sync_invocation_contract_test.go::TestSyncInvocationContractWorkflowTeamsSchedulerComposerConsistency` |
| Sync Invocation Run/Stream Equivalence| `integration/sync_invocation_contract_test.go::TestSyncInvocationContractRunStreamRemoteAggregateEquivalence` | `integration/sync_invocation_contract_test.go::TestSyncInvocationContractRunStreamRemoteAggregateEquivalence` |
| Sync Invocation Scheduler Canceled Mapping| `integration/sync_invocation_contract_test.go::TestSyncInvocationContractSchedulerCanceledTerminalMappingAndRetryable` | `orchestration/scheduler/a2a_adapter_test.go::TestExecuteClaimWithA2ACanceledTerminalMapsToFailedDeterministically` |
| Async Reporting Delivery| `integration/async_reporting_contract_test.go::TestAsyncReportingContractDeliveryMatrix` | `integration/async_reporting_contract_test.go::TestAsyncReportingContractDeliveryMatrix` |
| Async Reporting Dedup Replay| `integration/async_reporting_contract_test.go::TestAsyncReportingContractDedupAndReplayIdempotency` | `integration/async_reporting_contract_test.go::TestAsyncReportingContractDedupAndReplayIdempotency` |
| Async Reporting Run/Stream Equivalence| `integration/async_reporting_contract_test.go::TestAsyncReportingContractRunStreamEquivalence` | `integration/async_reporting_contract_test.go::TestAsyncReportingContractRunStreamEquivalence` |
| Async Reporting Recovery Replay| `integration/async_reporting_contract_test.go::TestAsyncReportingContractRecoveryReplayNoInflation` | `integration/async_reporting_contract_test.go::TestAsyncReportingContractRecoveryReplayNoInflation` |
| Delayed Dispatch Eligibility| `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractEarlyClaimBlockedThenReady` | `orchestration/scheduler/store_test.go::TestSchedulerClaimComposesDelayedAndRetryGate` |
| Delayed Dispatch Recovery| `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractRecoveryNoEarlyClaim` | `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractRecoveryNoEarlyClaim` |
| Delayed Dispatch Run/Stream Equivalence| `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractRunStreamSemanticEquivalence` | `integration/composer_contract_test.go::TestComposerContractDelayedChildRunStreamEquivalence` |
| Delayed Dispatch Async Compatibility| `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractAsyncReportingCompatibility` | `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractAsyncReportingCompatibility` |
| Tail Governance Cross-Mode Matrix| `integration/tail_governance_contract_test.go::TestTailGovernanceCrossModeMatrixRunStream` | `integration/tail_governance_contract_test.go::TestTailGovernanceCrossModeMatrixRunStream` |
| Tail Governance QoS+Recovery| `integration/tail_governance_contract_test.go::TestTailGovernanceQoSRecoveryRunStreamSemanticEquivalence` | `integration/tail_governance_contract_test.go::TestTailGovernanceQoSRecoveryRunStreamSemanticEquivalence` |
| Tail Governance Parser Compatibility| `observability/event/runtime_recorder_test.go::TestRuntimeRecorderTaskBoardParserCompatibilityAdditiveNullableDefault` | `runtime/diagnostics/store_test.go::TestStoreRunAsyncDelayedAggregateReplayIsIdempotent` |
| Tail Governance Async+Delayed Replay| `integration/delayed_dispatch_contract_test.go::TestDelayedDispatchContractAsyncDelayedReplayNoInflation` | `runtime/diagnostics/store_test.go::TestStoreRunAsyncDelayedAggregateReplayIsIdempotent` |
| Workflow Graph Composability Determinism| `integration/workflow_graph_composability_contract_test.go::TestWorkflowGraphComposabilityExpansionDeterminismAndCanonicalIDs` | `orchestration/workflow/composability_test.go::TestComposablePlanAndRunUseCanonicalExpandedIDs` |
| Workflow Graph Composability Compile Fail-Fast| `integration/workflow_graph_composability_contract_test.go::TestWorkflowGraphComposabilityCompileFailFastMatrix` | `orchestration/workflow/composability_test.go::TestComposableCompileFailuresArePreDispatchForRunAndStream` |
| Workflow Graph Composability Run/Stream+Resume| `integration/workflow_graph_composability_contract_test.go::TestWorkflowGraphComposabilityRunStreamEquivalenceAndResumeConsistency` | `orchestration/workflow/composability_test.go::TestComposableResumeKeepsExpandedStepDeterminism` |
| Workflow Graph Composability Composer Path| `integration/workflow_graph_composability_contract_test.go::TestWorkflowGraphComposabilityComposerManagedRemoteStep` | `integration/workflow_graph_composability_contract_test.go::TestWorkflowGraphComposabilityComposerManagedRemoteStep` |
| Collaboration Primitives Sync/Async/Delayed| `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesSyncMode` | `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesAsyncReportingMode` |
| Collaboration Primitives Delayed + Timeline| `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesDelayedDispatchMode` | `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesTimelineReasonAndCorrelation` |
| Collaboration Primitives Run/Stream + Recovery| `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesRunStreamEquivalence` | `integration/collaboration_primitives_contract_test.go::TestCollaborationPrimitivesReplayRecoveryConsistency` |
| Recovery Boundary Crash/Restart/Replay/Timeout Matrix| `integration/recovery_boundary_contract_test.go::TestRecoveryBoundaryCrashRestartReplayTimeoutMatrix` | `integration/composer_recovery_contract_test.go::TestComposerRecoveryBoundaryViolationClassifiedAsConflict` |
| Recovery Boundary Run/Stream Equivalence| `integration/recovery_boundary_contract_test.go::TestRecoveryBoundaryRunStreamEquivalence` | `integration/recovery_boundary_contract_test.go::TestRecoveryBoundaryRunStreamEquivalence` |
| Recovery Boundary Replay Idempotency| `integration/recovery_boundary_contract_test.go::TestRecoveryBoundaryReplayIdempotency` | `integration/composer_recovery_contract_test.go::TestComposerRecoveryReplayIdempotent` |
| Unified Query Filters + Empty Task Semantics| `runtime/diagnostics/store_test.go::TestStoreUnifiedRunQueryAndSemantics` | `integration/unified_query_contract_test.go::TestUnifiedQueryContractUnmatchedTaskIDEmptySet` |
| Unified Query Pagination + Cursor| `runtime/diagnostics/store_test.go::TestStoreUnifiedRunQueryValidationAndPagingBounds` | `runtime/diagnostics/store_test.go::TestStoreUnifiedRunQueryCursorDeterministicAndFailFast` |
| Unified Query Replay Idempotent Summary Query| `integration/unified_query_contract_test.go::TestUnifiedQueryContractReplayIdempotentSummaries` | `integration/unified_query_contract_test.go::TestUnifiedQueryContractReplayIdempotentSummaries` |
| Task Board Query Filters + Defaults| `orchestration/scheduler/query_test.go::TestTaskBoardQueryFilterDefaultsAndReadOnly` | `orchestration/scheduler/query_test.go::TestTaskBoardQueryValidationAndCursorDeterminism` |
| Task Board Query Backend Parity + Restore| `integration/task_board_query_contract_test.go::TestTaskBoardQueryContractMemoryFileParity` | `integration/task_board_query_contract_test.go::TestTaskBoardQueryContractSnapshotRestoreStability` |
| Task Board Query Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Task Board Manual Control Action Matrix + Retry Budget| `orchestration/scheduler/control_test.go::TestTaskBoardControlValidationAndStateMatrixFailFast`、`orchestration/scheduler/control_test.go::TestTaskBoardControlRetryTerminalAndManualRetryBudget` | `orchestration/scheduler/control_test.go::TestTaskBoardControlOperationIDIdempotencyAndReplayStability` |
| Task Board Manual Control Backend Parity + Run/Stream| `integration/task_board_control_contract_test.go::TestTaskBoardControlContractMemoryFileParity`、`integration/task_board_control_contract_test.go::TestTaskBoardControlContractRunStreamSemanticEquivalence` | `integration/task_board_control_contract_test.go::TestTaskBoardControlContractDiagnosticsReplayIdempotent` |
| Task Board Manual Control Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Runtime Readiness Preflight Classification + Strict| `runtime/config/readiness_test.go::TestManagerReadinessPreflightClassificationMatrix` | `runtime/config/readiness_test.go::TestManagerReadinessPreflightStrictEscalation` |
| Runtime Readiness Determinism + Composer Parity| `integration/runtime_readiness_contract_test.go::TestRuntimeReadinessContractDeterministicAndComposerParity` | `orchestration/composer/composer_test.go::TestComposerReadinessPreflightPassthroughAndReadOnly` |
| Runtime Readiness Diagnostics Additive + Replay| `runtime/diagnostics/store_test.go::TestStoreRunReadinessAdditiveFieldsPersistAndReplayIdempotent`、`runtime/diagnostics/store_test.go::TestStoreRunArbitrationVersionGovernanceAdditiveFieldsReplayIdempotent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderReadinessParserCompatibilityAdditiveNullableDefault`、`observability/event/runtime_recorder_test.go::TestRuntimeRecorderArbitrationExplainabilityParserCompatibilityAdditiveNullableDefault`、`observability/event/runtime_recorder_test.go::TestRuntimeRecorderArbitrationVersionGovernanceParserCompatibilityAdditiveNullableDefault` |
| Runtime Readiness Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Adapter Health Probe Core Taxonomy + Timeout/Cache| `adapter/health/health_test.go::TestRunnerProbeCacheReuseWithinTTL` | `adapter/health/health_test.go::TestRunnerProbeTimeoutClassification` |
| Adapter Health Runtime Config + Readiness Mapping| `runtime/config/config_test.go::TestAdapterHealthConfigEnvOverridePrecedence`、`runtime/config/readiness_test.go::TestManagerReadinessPreflightAdapterHealthRequiredOptionalMapping` | `runtime/config/manager_test.go::TestManagerAdapterHealthInvalidReloadRollsBack`、`runtime/config/readiness_test.go::TestManagerReadinessPreflightAdapterHealthStrictRequiredUnavailableBlocked` |
| Adapter Health Diagnostics Additive + Replay| `runtime/diagnostics/store_test.go::TestStoreRunReadinessAdditiveFieldsPersistAndReplayIdempotent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderAdapterHealthGovernanceParserCompatibilityAdditiveNullableDefault` |
| Adapter Health Conformance Matrix（Offline Deterministic）| `integration/adapterconformance/harness_test.go::TestAdapterConformanceHealthMatrixRequiredUnavailable` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceHealthMatrixOptionalUnavailableDowngradeDeterministic` |
| Adapter Health Gate Path| `scripts/check-adapter-conformance.sh`、`scripts/check-quality-gate.sh` | `scripts/check-adapter-conformance.ps1`、`scripts/check-quality-gate.ps1` |
| Adapter Health Governance Config + Reload Rollback| `runtime/config/config_test.go::TestAdapterHealthConfigDefaults`、`runtime/config/config_test.go::TestAdapterHealthConfigValidationRejectsInvalidDurations` | `runtime/config/manager_test.go::TestManagerAdapterHealthGovernanceInvalidReloadRollsBack` |
| Adapter Health Governance Readiness Mapping + Admission Parity| `runtime/config/readiness_test.go::TestManagerReadinessPreflightAdapterHealthCircuitOpenStrictAndNonStrictMapping`、`runtime/config/readiness_test.go::TestManagerReadinessPreflightAdapterHealthHalfOpenDegradedAndGovernanceSummary` | `integration/runtime_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionContractAdapterCircuitOpenRunStreamParity` |
| Adapter Health Governance Diagnostics Additive + Replay| `runtime/diagnostics/store_test.go::TestStoreRunReadinessAdditiveFieldsPersistAndReplayIdempotent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderAdapterHealthGovernanceParserCompatibilityAdditiveNullableDefault` |
| Adapter Health Governance Conformance Matrix（Offline Deterministic）| `integration/adapterconformance/harness_test.go::TestAdapterConformanceHealthGovernanceMatrixStateTransitionDeterministic` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceHealthGovernanceDiagnosticsReplayIdempotent` |
| Adapter Health Governance Gate Path| `scripts/check-adapter-conformance.sh`、`scripts/check-quality-gate.sh` | `scripts/check-adapter-conformance.ps1`、`scripts/check-quality-gate.ps1` |
| Runtime Readiness Admission Config + Mapping| `runtime/config/config_test.go::TestRuntimeReadinessAdmissionConfigDefaults`、`runtime/config/readiness_test.go::TestManagerReadinessAdmissionReadyAllowAndDegradedPolicyMapping` | `runtime/config/manager_test.go::TestManagerRuntimeReadinessAdmissionInvalidReloadRollsBack`、`runtime/config/readiness_test.go::TestManagerReadinessAdmissionBlockedDeny` |
| Runtime Readiness Admission Run/Stream + No-Side-Effects| `orchestration/composer/composer_test.go::TestComposerReadinessAdmissionDegradedPolicyAllowRunAndStreamEquivalent` | `integration/runtime_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionContractBlockedDenyRunStreamEquivalentAndNoSideEffects` |
| Runtime Readiness Admission Diagnostics Additive + Replay| `runtime/diagnostics/store_test.go::TestStoreRunReadinessAdditiveFieldsPersistAndReplayIdempotent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderReadinessParserCompatibilityAdditiveNullableDefault` |
| Runtime Readiness Admission Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Diagnostics Cardinality Governance Config + Reload Rollback| `runtime/config/config_test.go::TestDiagnosticsCardinalityEnvOverridePrecedence`、`runtime/config/config_test.go::TestDiagnosticsCardinalityEnabledRejectsMalformedBoolean` | `runtime/config/manager_test.go::TestManagerDiagnosticsCardinalityInvalidReloadRollsBack` |
| Diagnostics Cardinality Governance Overflow Policy + Deterministic Truncation| `runtime/diagnostics/store_test.go::TestStoreRunCardinalityTruncateAndRecordDeterministic` | `runtime/diagnostics/store_test.go::TestStoreRunCardinalityFailFastRejectsOverflowPayload` |
| Diagnostics Cardinality Governance Run/Stream + Replay + Parity| `integration/diagnostics_cardinality_contract_test.go::TestDiagnosticsCardinalityContractDeterministicTruncationRunStreamEquivalent` | `integration/diagnostics_cardinality_contract_test.go::TestDiagnosticsCardinalityContractReplayIdempotentAggregates` |
| Diagnostics Cardinality Governance Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Operation Profiles Config Validation + Reload Rollback| `runtime/config/config_test.go::TestRuntimeOperationProfilesValidationRejectsInvalidValues` | `runtime/config/manager_test.go::TestManagerRuntimeOperationProfilesInvalidReloadRollsBack` |
| Timeout Resolution Precedence + Clamp + Query Surface| `integration/timeout_resolution_contract_test.go::TestTimeoutResolutionContractValidationPrecedenceClampAndTaskBoard` | `orchestration/composer/composer_test.go::TestComposerSpawnChildTimeoutResolutionPrecedenceAndSummary` |
| Timeout Resolution Parent Budget Exhausted Reject| `integration/timeout_resolution_contract_test.go::TestTimeoutResolutionContractParentBudgetExhaustedRejectClassification` | `orchestration/scheduler/store_test.go::TestSchedulerSpawnChildRejectsExhaustedParentBudget` |
| Timeout Resolution Run/Stream + Memory/File Parity| `integration/timeout_resolution_contract_test.go::TestTimeoutResolutionContractRunStreamAndMemoryFileParity` | `integration/timeout_resolution_contract_test.go::TestTimeoutResolutionContractRunStreamAndMemoryFileParity` |
| Timeout Resolution Replay Idempotency + Parser Compatibility| `integration/timeout_resolution_contract_test.go::TestTimeoutResolutionContractReplayIdempotency` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderTimeoutResolutionParserCompatibilityAdditiveNullableDefault` |
| Timeout Resolution Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-quality-gate.sh` |
| Readiness-Timeout-Health Replay Fixture Composite Matrix + Parity| `integration/readiness_timeout_health_replay_contract_test.go::TestReadinessTimeoutHealthReplayContractCompositeFixtureSuite` | `tool/diagnosticsreplay/composite_test.go::TestReplayContractCompositeFixtureSuccessAndDeterministicNormalizedOutput` |
| Readiness-Timeout-Health Replay Fixture Drift Guard| `integration/readiness_timeout_health_replay_contract_test.go::TestReadinessTimeoutHealthReplayContractDriftGuardFailFast` | `tool/diagnosticsreplay/composite_test.go::TestReplayContractCompositeFixtureMissingAxisSchemaMismatch`、`tool/diagnosticsreplay/composite_test.go::TestReplayContractCompositeFixtureSemanticDrift` |
| Readiness-Timeout-Health Replay Fixture Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Cross-Domain Arbitration Explainability Secondary + Hint Taxonomy| `runtime/config/primary_reason_arbitration_test.go::TestArbitratePrimaryReasonSecondaryReasonsBoundedDeterministicAndDeduplicated`、`runtime/config/readiness_test.go::TestManagerReadinessPreflightStrictEscalation` | `runtime/config/primary_reason_arbitration_test.go::TestArbitratePrimaryReasonUnknownPrimaryCodeFailFast` |
| Cross-Domain Arbitration Explainability Run/Stream Admission Parity| `integration/runtime_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionContractBlockedDenyRunStreamEquivalentAndNoSideEffects` | `integration/runtime_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionContractAdapterCircuitOpenRunStreamParity` |
| Cross-Domain Arbitration Explainability Replay Drift Guard| `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Cross-Domain Arbitration Explainability Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Arbitration Version Governance Resolver + Fail-Fast Mapping| `runtime/config/primary_reason_arbitration_test.go::TestArbitratePrimaryReasonIncludesVersionGovernanceTraceability`、`runtime/config/readiness_test.go::TestManagerReadinessPreflightWithRequestArbitrationVersionUnsupported` | `runtime/config/primary_reason_arbitration_test.go::TestArbitratePrimaryReasonUnsupportedVersionFailFast`、`runtime/config/primary_reason_arbitration_test.go::TestArbitratePrimaryReasonCompatibilityMismatchFailFast` |
| Arbitration Version Governance Run/Stream + Memory/File Parity| `integration/arbitration_version_governance_contract_test.go::TestArbitrationVersionGovernanceContractRunStreamParitySupportedRequested`、`integration/arbitration_version_governance_contract_test.go::TestArbitrationVersionGovernanceContractMemoryFileParity` | `integration/arbitration_version_governance_contract_test.go::TestArbitrationVersionGovernanceContractRunStreamParityUnsupportedFailFast` |
| Arbitration Version Governance Replay Drift Guard| `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Arbitration Version Governance Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Sandbox Execution Isolation Run/Stream + Capability Negotiation| `integration/sandbox_execution_isolation_contract_test.go::TestSandboxExecutionIsolationContractRunStreamSecurityDeliveryParity`、`integration/sandbox_execution_isolation_contract_test.go::TestSandboxExecutionIsolationContractCapabilityNegotiationDeny` | `core/runner/runner_test.go::TestRunSandboxTimeoutDenyEmitsCanonicalTimelineReason`、`core/runner/runner_test.go::TestSecurityEventContractSandboxCapabilityMismatchDenyTriggersCallback` |
| Sandbox Execution Isolation Backend Compatibility + Conformance Harness| `integration/sandbox_execution_isolation_contract_test.go::TestSandboxExecutionIsolationContractBackendCompatibilityMatrixSmoke`、`integration/sandboxconformance/harness_test.go::TestSandboxExecutorConformanceCanonicalExecSpecInteroperability` | `integration/sandboxconformance/harness_test.go::TestSandboxExecutorConformanceCapabilityNegotiationDriftDeterministic` |
| Sandbox Execution Isolation Gate Path| `scripts/check-security-sandbox-contract.sh` | `scripts/check-security-sandbox-contract.ps1` |
| Mainstream Sandbox External Executor Backends Matrix| `adapter/sandboxexternal/executor_test.go::TestLocalExecutorRunsCommand`、`integration/sandboxconformance/external_matrix_test.go::TestExternalBackendMatrixConforms` | `adapter/sandboxexternal/executor_test.go::TestCloudAdapterUnconfiguredReportsBackendUnavailable`、`integration/sandboxconformance/external_matrix_test.go::TestExternalBackendMissingCapabilityFails` |
| Mainstream Sandbox External Executor Backends Config Registration| `runtime/config/sandbox_external_backend_test.go::TestSecuritySandboxExternalBackendAcceptsMappedCanonicalProfile` | `runtime/config/sandbox_external_backend_test.go::TestSecuritySandboxExternalBackendRejectsCanonicalMismatch`、`runtime/config/sandbox_external_backend_test.go::TestSecuritySandboxExternalBackendRejectsUnknownRuntime` |
| Mainstream Sandbox External Executor Backends Failure Taxonomy| `integration/sandboxconformance/external_fixture_test.go::TestExternalFailureFixturesCoverEveryRuntimeAndKind`、`integration/sandboxconformance/external_fixture_test.go::TestExternalFailureReasonsAreFrozen` | `integration/sandboxconformance/external_fixture_test.go::TestValidateExternalFailureFixturesRejectsDrift`、`integration/sandboxconformance/external_fixture_test.go::TestExternalRunStreamParityForSuccessAndFailure` |
| Mainstream Sandbox External Executor Backends Gate Path| `scripts/check-sandbox-external-executor-conformance.sh` | `scripts/check-sandbox-external-executor-conformance.ps1` |
| Sandbox Rollout Governance Phase/Health/Capacity Mapping| `runtime/config/config_test.go::TestSandboxRolloutPhaseTransitionValidation`、`runtime/config/manager_test.go::TestManagerSandboxRolloutGovernanceRecordRunAutoFreeze`、`runtime/config/readiness_test.go::TestManagerReadinessAdmissionSandboxCapacityPolicyMapping` | `runtime/config/manager_test.go::TestSecuritySandboxRolloutPhaseTransitionReloadRollsBack`、`runtime/config/manager_test.go::TestManagerSandboxRolloutUnfreezeRequiresCooldownAndToken` |
| Sandbox Rollout Governance Run/Stream Admission + Timeline Parity| `orchestration/composer/composer_test.go::TestComposerReadinessAdmissionSandboxRolloutFrozenRunAndStreamEquivalent`、`orchestration/composer/composer_test.go::TestComposerReadinessAdmissionSandboxCapacityThrottlePolicyParity` | `orchestration/composer/composer_test.go::TestComposerReadinessAdmissionSandboxRolloutTimelineReasonParity` |
| Sandbox Rollout Governance Recorder + Replay Drift Guard| `observability/event/runtime_recorder_test.go::TestRuntimeRecorderParsesSandboxRolloutGovernanceFields`、`tool/diagnosticsreplay/arbitration_test.go::TestReplayContractArbitrationMixedSandboxRolloutMemoryReactSandboxEgressCompatibility` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderSandboxRolloutParserCompatibilityAdditiveNullableDefault`、`tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Sandbox Rollout Governance Gate Path| `scripts/check-sandbox-rollout-governance-contract.sh` | `scripts/check-sandbox-rollout-governance-contract.ps1` |
| Sandbox Lifecycle Success Cost Evidence Projection (`sandbox_lifecycle_success_cost_evidence.v1`)| `tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_test.go::TestReplaySandboxLifecycleSuccessCostEvidenceValidatesBoundedPrivacySafeEvidence`、`tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_test.go::TestReplaySandboxLifecycleSuccessCostEvidenceClassifiesLifecycleContinuity`、`tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_test.go::TestReplaySandboxLifecycleSuccessCostEvidenceCountsOnlyTerminalSuccess` | `tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_test.go` 中 privacy/boundary、continuity、terminal-success-only 与 Run/Stream parity 场景 |
| Sandbox Lifecycle Success Cost Evidence Replay Fixture/Drift| `tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_fixture_test.go::TestReplaySandboxLifecycleSuccessCostEvidenceFixtureIsVersionedBoundedAndIdempotent` | `tool/diagnosticsreplay/sandbox_lifecycle_success_cost_evidence_fixture_test.go::TestReplaySandboxLifecycleSuccessCostEvidenceFixtureDetectsDrift`、`TestReplaySandboxLifecycleSuccessCostEvidenceFixtureIgnoresUnknownFields` |
| Sandbox Lifecycle Success Cost Evidence Boundary| `tool/contributioncheck/sandbox_lifecycle_success_cost_evidence_boundary_test.go::TestSandboxLifecycleSuccessCostEvidenceRemainsReferenceOnly` | `tool/contributioncheck/sandbox_lifecycle_success_cost_evidence_boundary_test.go::TestSandboxLifecycleSuccessCostEvidenceGateScriptsPreserveParity` |
| Sandbox Lifecycle Success Cost Evidence Gate Path| `scripts/check-sandbox-lifecycle-success-cost-evidence-contract.sh` | `scripts/check-sandbox-lifecycle-success-cost-evidence-contract.ps1` |
| Sandbox Lifecycle Success Cost Evidence Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Mailbox Contract Sync/Async/Delayed Convergence| `integration/mailbox_contract_test.go::TestMailboxContractSyncAsyncDelayedConvergenceRunStreamSemanticEquivalence` | `orchestration/invoke/mailbox_bridge_test.go::TestMailboxBridgeInvokeAsyncPublishesResultFromReport` |
| Mailbox Contract Query + Correlation Mapping| `runtime/diagnostics/store_test.go::TestStoreMailboxQueryAndAggregates` | `runtime/diagnostics/store_test.go::TestStoreMailboxQueryValidationAndCursorDeterminism` |
| Mailbox Contract Backend Parity + Restore Determinism| `integration/mailbox_contract_test.go::TestMailboxContractMemoryFileParityAndRestoreReplayDeterminism` | `orchestration/mailbox/mailbox_test.go::TestMailboxSnapshotRestoreMemoryFileParity` |
| Mailbox Contract Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Redis Coordinator Fencing/CAS Contract| `core/sourcecoordination/contract_test.go::TestCoordinatorContractRedis`、`core/sourcecoordination/redis_test.go::TestRedisCoordinatorAcquireBlocksForeignWriterAndRefreshesOwnLease` | `core/sourcecoordination/redis_test.go::TestRedisCoordinatorRejectsForeignAndExpiredLease`、`core/sourcecoordination/redis_test.go::TestRedisCoordinatorDeploymentScopeFailClosed` |
| Redis Cross-Instance Mailbox Contract| `orchestration/mailbox/store_contract_test.go::TestStoreContractRedis`、`orchestration/mailbox/store_contract_test.go::TestRedisStoreCrossInstanceVisibility` | `orchestration/mailbox/store_contract_test.go::TestRedisStoreUnavailableFailsClosed`、`orchestration/mailbox/store_contract_test.go::TestRedisStoreSnapshotRestoreAcrossInstances` |
| Redis Cross-Instance Instance Registry Contract| `orchestration/instanceregistry/registry_test.go::TestRegistryContractRedis`、`orchestration/instanceregistry/registry_test.go::TestRedisRegistryTTLExpiryRemovesInstance` | `orchestration/instanceregistry/registry_test.go::TestRedisRegistryUnavailableFailsClosed`、`orchestration/instanceregistry/registry_test.go::TestRedisRegistryHeartbeatRefreshesTTL` |
| Redis Coordination Config Fail-Fast Contract| `runtime/config/coordination_test.go::TestValidateCoordinationConfigFailFastRules`、`core/history/deployment_test.go::TestOpenOwnerStoreAdmitsCrossMachineWithRedisCoordinator` | `runtime/config/coordination_test.go::TestDefaultCoordinationConfigIsFailClosedSingleInstance`、`core/history/testdata/owner_store_deployment.v1.json` |
| Redis Cross-Instance Coordination Gate Path| `scripts/check-redis-coordination-contract.sh` | `scripts/check-redis-coordination-contract.ps1` |
| Async-Await Lifecycle Scheduler Transition + Timeout| `orchestration/scheduler/async_await_test.go::TestSchedulerAsyncAwaitTransitionAndCommit` | `orchestration/scheduler/async_await_test.go::TestSchedulerAsyncAwaitTimeoutTerminalizationAndLateReportDrop` |
| Async-Await Lifecycle Run/Stream + Backend Parity| `integration/async_reporting_contract_test.go::TestAsyncReportingContractAwaitingLifecycleRunStreamEquivalence` | `integration/async_reporting_contract_test.go::TestAsyncReportingContractAwaitingLifecycleMemoryFileParity` |
| Async-Await Lifecycle Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Async-Await Reconcile Callback-Loss Fallback| `integration/async_await_reconcile_contract_test.go::TestAsyncAwaitReconcileContractCallbackLossFallbackConvergence` | `orchestration/scheduler/async_reconcile_test.go::TestSchedulerReconcileNotFoundKeepsAwaitingUntilTimeout` |
| Async-Await Reconcile Run/Stream + Backend Parity| `integration/async_await_reconcile_contract_test.go::TestAsyncAwaitReconcileContractRunStreamSemanticEquivalence` | `integration/async_await_reconcile_contract_test.go::TestAsyncAwaitReconcileContractMemoryFileParity` |
| Async-Await Reconcile Replay Idempotency| `integration/async_await_reconcile_contract_test.go::TestAsyncAwaitReconcileContractReplayIdempotencyForMixedCallbackPollEvents` | `orchestration/scheduler/async_reconcile_test.go::TestSchedulerAsyncTerminalArbitrationFirstTerminalWinsAndConflictOnce` |
| Async-Await Reconcile Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Collaboration Retry Default Disabled + Transport-Only| `integration/collaboration_retry_contract_test.go::TestCollaborationRetryContractDisabledDefaultNoRetry` | `integration/collaboration_retry_contract_test.go::TestCollaborationRetryContractEnabledConvergenceAndTransportOnly` |
| Collaboration Retry Scheduler Single-Owner| `integration/collaboration_retry_contract_test.go::TestCollaborationRetryContractSchedulerNoDoubleRetry` | `integration/distributed_subagent_scheduler_contract_test.go::TestA2ASchedulerRetryAndErrorLayerNormalization` |
| Collaboration Retry Run/Stream + Replay Idempotency| `integration/collaboration_retry_contract_test.go::TestCollaborationRetryContractRunStreamAndReplayIdempotent` | `runtime/diagnostics/store_test.go::TestStoreRunCollabAggregateReplayIsIdempotent` |
| Canonical Invoke Entrypoint Sync Public Surface Guard| `integration/sync_invocation_contract_test.go::TestSyncInvocationContractCanonicalMailboxOnlyPublicEntrypoints` | `tool/contributioncheck/canonical_invoke_test.go::TestCanonicalMailboxInvokeEntrypoints` |
| Canonical Invoke Entrypoint Async Public Surface Guard| `integration/async_reporting_contract_test.go::TestAsyncReportingContractLegacyDirectAsyncEntrypointNotSupportedPublicly` | `tool/contributioncheck/canonical_invoke_test.go::TestCanonicalMailboxInvokeEntrypoints` |
| Canonical Invoke Entrypoint Mailbox Convergence Guard| `integration/mailbox_contract_test.go::TestMailboxContractCanonicalEntrypointConvergenceGuard` | `scripts/check-canonical-mailbox-entrypoints.sh` |
| Canonical Invoke Entrypoint Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-quality-gate.sh` |
| Shared Mailbox Runtime Wiring Enabled/Disabled Activation| `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringEnabledMatrix` | `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringEnabledMatrix` |
| Shared Mailbox Runtime Wiring File Fallback Diagnostics| `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringFileFallbackAndDiagnostics` | `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringFileFallbackAndDiagnostics` |
| Shared Mailbox Runtime Wiring Run/Stream + Memory/File Parity| `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringRunStreamMemoryFileParity` | `integration/composer_contract_test.go::TestComposerContractMailboxRuntimeWiringRunStreamMemoryFileParity` |
| Shared Mailbox Runtime Wiring Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-quality-gate.sh` |
| Mailbox Lifecycle Worker Run/Stream Equivalence| `integration/mailbox_contract_test.go::TestMailboxContractWorkerLifecycleRunStreamSemanticEquivalence` | `orchestration/mailbox/mailbox_test.go::TestMailboxWorkerRunOnceDefaultRequeuePolicy` |
| Mailbox Lifecycle Worker Memory/File Parity| `integration/mailbox_contract_test.go::TestMailboxContractWorkerLifecycleMemoryFileParity` | `orchestration/mailbox/mailbox_test.go::TestMailboxLifecycleObserverExpiredAndDeadLetter` |
| Mailbox Lifecycle Worker Disabled Baseline + Taxonomy Guard| `integration/mailbox_contract_test.go::TestMailboxContractWorkerDisabledNoopBaseline` | `integration/mailbox_contract_test.go::TestMailboxContractLifecycleReasonTaxonomyGuard` |
| Mailbox Lifecycle Worker Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Mailbox Worker Lease Reclaim Run/Stream Equivalence| `integration/mailbox_contract_test.go::TestMailboxContractWorkerRecoverReclaimRunStreamSemanticEquivalence` | `orchestration/mailbox/mailbox_test.go::TestMailboxWorkerReclaimsStaleInflightOnConsume` |
| Mailbox Worker Lease Reclaim Memory/File Parity| `integration/mailbox_contract_test.go::TestMailboxContractWorkerRecoverReclaimMemoryFileParity` | `integration/mailbox_contract_test.go::TestMailboxContractWorkerHeartbeatNoPrematureReclaim` |
| Mailbox Worker Panic Recover Policy Mapping| `integration/mailbox_contract_test.go::TestMailboxContractWorkerPanicNackPolicyDeterministic` | `orchestration/mailbox/mailbox_test.go::TestMailboxWorkerPanicRecoveryPolicyMapping` |
| Mailbox Agent Handler Pause Restore Fresh-Process Matrix| `orchestration/mailbox/worker_continuation_test.go::TestContinuationWorkerFreshProcessRestoresEveryPauseReason` | `orchestration/mailbox/worker_continuation_test.go::TestContinuationWorkerResumerPauseCreatesSuccessorWithoutRerunningHandler` |
| Mailbox Agent Handler Pause Restore Failure/Terminal Policy| `orchestration/mailbox/worker_continuation_test.go::TestContinuationWorkerResumeFailureUsesOwnerRetryAndDLQ` | `orchestration/mailbox/worker_continuation_test.go::TestContinuationWorkerLeaseLossDoesNotInvokeResumer` |
| Mailbox Agent Handler Pause Restore Replay Fixture| `tool/diagnosticsreplay/mailbox_agent_pause_restore_test.go::TestMailboxAgentPauseRestoreReplayFixture` | `tool/diagnosticsreplay/mailbox_agent_pause_restore.go::ReplayMailboxAgentPauseRestoreFixtureJSON` |
| Mailbox Agent Pause Restore Gate Path| `scripts/check-mailbox-agent-pause-restore-contract.sh` | `scripts/check-mailbox-agent-pause-restore-contract.ps1` |
| Mailbox Worker Lease/Panic Gate Path| `scripts/check-multi-agent-shared-contract.sh` | `scripts/check-multi-agent-shared-contract.ps1` |
| Multi-Agent Mainline Performance Benchmark Matrix| `integration/benchmark_test.go::BenchmarkMultiAgentMainlineSyncInvocation`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineAsyncReporting`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineDelayedDispatch`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineRecoveryReplay` | `scripts/check-multi-agent-performance-regression.sh`、`scripts/check-multi-agent-performance-regression.ps1` |
| Multi-Agent Mainline Performance Gate Integration| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Diagnostics Query Performance Benchmark Matrix| `integration/benchmark_test.go::BenchmarkDiagnosticsQueryRuns`、`integration/benchmark_test.go::BenchmarkDiagnosticsQueryRunsSandboxEnriched`、`integration/benchmark_test.go::BenchmarkDiagnosticsQueryMailbox`、`integration/benchmark_test.go::BenchmarkDiagnosticsMailboxAggregates` | `scripts/check-diagnostics-query-performance-regression.sh`、`scripts/check-diagnostics-query-performance-regression.ps1` |
| Diagnostics Query Performance Gate Integration| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| A64 Observability Pipeline Benchmark Matrix| `observability/event/benchmark_test.go::BenchmarkRuntimeExporterBatch`、`observability/event/benchmark_test.go::BenchmarkEventDispatcherFanout`、`observability/event/benchmark_test.go::BenchmarkJSONLoggerEmit` | `go test ./observability/event -run '^$' -bench 'BenchmarkRuntimeExporterBatch\|BenchmarkEventDispatcherFanout\|BenchmarkJSONLoggerEmit' -benchmem` |
| A64 Semantic Stability Gate Path| `scripts/check-a64-semantic-stability-contract.sh` | `scripts/check-a64-semantic-stability-contract.ps1` |
| A64 Performance Regression Gate Path| `scripts/check-a64-performance-regression.sh` | `scripts/check-a64-performance-regression.ps1` |
| A64 Impacted Gate Selection Path| `scripts/check-a64-impacted-gate-selection.sh` | `scripts/check-a64-impacted-gate-selection.ps1` |
| A64 Harnessability Scorecard Gate Path| `scripts/check-a64-harnessability-scorecard.sh` | `scripts/check-a64-harnessability-scorecard.ps1` |
| A64 Harnessability Scorecard Baseline Profile| `scripts/a64-harnessability-scorecard-baseline.env` | `scripts/a64-harnessability-scorecard-baseline.env` |
| A64 Gate Latency Budget Path| `scripts/check-a64-gate-latency-budget.sh` | `scripts/check-a64-gate-latency-budget.ps1` |
| A64 Gate Latency Baseline Profile| `scripts/a64-gate-latency-baseline.env` | `scripts/a64-gate-latency-baseline.env` |
| Full-Chain Reference Example Smoke Gate| `scripts/check-full-chain-example-smoke.sh` | `scripts/check-full-chain-example-smoke.ps1` |
| Full-Chain Reference Example Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| External Adapter Template Docs Consistency| `scripts/check-docs-consistency.sh` | `scripts/check-docs-consistency.ps1` |
| External Adapter Template Contribution Traceability| `tool/contributioncheck/adapter_docs_test.go::TestAdapterOnboardingDocsConsistency` | `tool/contributioncheck/adapter_docs_test.go::TestAdapterOnboardingDocsConsistency` |
| Explicit Model Capability Adapter Core Contract | `adapter/modelcapability/adapter_test.go::TestNewNormalizesAndDiscoversExplicitCapabilities`、`adapter/modelcapability/adapter_test.go::TestAdapterDelegatesModelCallsAndErrors` | `adapter/modelcapability/adapter_test.go::TestNewRejectsInvalidConfiguration` |
| Model Stream Capability Discovery Preflight Diagnostics | `core/runner/runner_test.go::TestStreamExplicitCapabilityAdapterOptsInStreaming`、`integration/model_capability_adapter_contract_test.go::TestExplicitModelCapabilityAdapterPreservesRunStreamAdmission` | `core/runner/runner_test.go::TestStreamCapabilityPreflightNamesMissingDiscoveryContract`、`integration/model_capability_adapter_contract_test.go::TestMinimalModelWithoutDiscoveryIsNotInvokedByStrictStream` |
| External Adapter Conformance Matrix| `integration/adapterconformance/harness_test.go::TestAdapterConformanceMCPNormalizationAndFailFast`、`integration/adapterconformance/harness_test.go::TestAdapterConformanceModelRunStreamAndDowngrade`、`integration/adapterconformance/harness_test.go::TestAdapterConformanceToolInvocationAndFailFast` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceTemplateTraceabilityAndDriftGuard` |
| External Adapter Conformance Gate Path| `scripts/check-adapter-conformance.sh` | `scripts/check-adapter-conformance.ps1` |
| Adapter Scaffold Determinism + Conflict| `adapter/scaffold/scaffold_test.go::TestBuildPlanDeterministic`、`adapter/scaffold/scaffold_test.go::TestGenerateConflictFailFastNoPartialWrite`、`adapter/scaffold/scaffold_test.go::TestGenerateForceOverwrite` | `adapter/scaffold/scaffold_test.go::TestDefaultOutputPathWhenOutputOmitted` |
| Adapter Scaffold Bootstrap Mapping + Offline Executable| `adapter/scaffold/scaffold_test.go::TestBuildPlanIncludesCategoryBootstrapHints` | `adapter/scaffold/scaffold_test.go::TestGeneratedConformanceBootstrapOfflineExecutable` |
| Adapter Scaffold Drift Gate Path| `scripts/check-adapter-scaffold-drift.sh` | `scripts/check-adapter-scaffold-drift.ps1` |
| Adapter Manifest Contract Core Validation| `adapter/manifest/manifest_test.go::TestParseAndValidateManifestSuccess` | `adapter/manifest/manifest_test.go::TestParseManifestDetectsMissingFieldDeterministically` |
| Adapter Manifest Runtime Activation| `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestActivationSuccess` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestRequiredCapabilityFailFast` |
| Adapter Manifest Scaffold/Conformance Alignment| `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestProfileAlignmentForFixtures` | `adapter/scaffold/scaffold_test.go::TestBuildPlanIncludesCategoryBootstrapHints` |
| Adapter Manifest Contract Gate Path| `scripts/check-adapter-manifest-contract.sh` | `scripts/check-adapter-manifest-contract.ps1` |
| Adapter Capability Negotiation Core Semantics| `adapter/capability/negotiation_test.go::TestNegotiateBestEffortOptionalDowngrade` | `adapter/capability/negotiation_test.go::TestNegotiateFailFastOptionalRequestedRejected` |
| Adapter Capability Negotiation Run/Stream Equivalence| `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestNegotiationRunStreamSemanticEquivalent` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestNegotiationInvalidStrategy` |
| Adapter Capability Negotiation Scaffold + Conformance Alignment| `adapter/scaffold/scaffold_test.go::TestBuildPlanIncludesCategoryBootstrapHints` | `integration/adapterconformance/harness_test.go::TestAdapterConformanceManifestProfileAlignmentForFixtures` |
| Adapter Capability Negotiation Gate Path| `scripts/check-adapter-capability-contract.sh` | `scripts/check-adapter-capability-contract.ps1` |
| Adapter Contract Profile Versioning Core Validation| `adapter/profile/profile_test.go::TestValidateCompatibilityDefaultWindow` | `adapter/profile/profile_test.go::TestValidateCompatibilityOutOfWindow` |
| Adapter Contract Profile Versioning Manifest Integration| `adapter/manifest/manifest_test.go::TestActivateManifestCompatibilityAndCapabilities` | `adapter/manifest/manifest_test.go::TestActivateManifestRejectsProfileOutOfWindow` |
| Adapter Contract Replay Fixtures| `integration/adaptercontractreplay/replay_test.go::TestReplayContractManifestCompatibility` | `integration/adaptercontractreplay/replay_test.go::TestReplayContractNegotiationTaxonomy` |
| Adapter Contract Replay Gate Path| `scripts/check-adapter-contract-replay.sh` | `scripts/check-adapter-contract-replay.ps1` |
| Cross-provider Handoff/Stream-edge Replay | `tool/diagnosticsreplay/provider_handoff_stream_edge_test.go::TestEvaluateProviderHandoffStreamEdgeFixtureSuccessIsIdempotent` | `tool/diagnosticsreplay/provider_handoff_stream_edge_test.go::TestProviderHandoffStreamEdgeReplayClassifiesDrift`、`TestProviderHandoffStreamEdgeReplayClassifiesParityAndIdempotency` |
| Cross-provider Handoff/Stream-edge Gate Path | `scripts/check-provider-handoff-stream-edge-contract.sh` | `scripts/check-provider-handoff-stream-edge-contract.ps1` |
| Provider Request Projection Adapter Audit | `model/openai/request_projection_test.go::TestRequestProjectionAuditStreamShape`、`model/openai/request_projection_test.go::TestRequestProjectionAuditRunShape`、`model/anthropic/request_projection_test.go::TestNativeMessageParamsPreserveRolesInputAndToolResult`、`model/gemini/request_projection_test.go::TestNativeGenerateRequestPreservesRolesInputAndFunctionResponse` | `model/anthropic/request_projection_test.go::TestRequestProjectionAuditRunBoundaryProjection`、`model/gemini/request_projection_test.go::TestRequestProjectionAuditRunStreamParity` |
| Provider Request Projection Replay Fixture (`provider_request_projection.v1`) | `tool/diagnosticsreplay/request_projection_test.go::TestProviderRequestProjectionFixtureReplays` | `tool/diagnosticsreplay/request_projection_test.go::TestProviderRequestProjectionReplayClassifiesDrift`、`tool/diagnosticsreplay/request_projection_test.go::TestProviderRequestProjectionReplayRejectsBounds` |
| Provider Request Projection Cache Usage Compatibility | `core/types/token_usage_semantics_test.go::TestTokenUsageJSONShapeIsFrozen`、`core/types/types_test.go::TestModelResponseCacheUsageRoundTrip`、`model/conformance/request_projection_test.go::TestCacheUsageProjectionAcceptsNormalizedReadWriteTotalAndSource`、provider `TestGenerateProjectsCacheUsageOnModelResponse` suites | `model/conformance/request_projection_test.go::TestCacheUsageProjectionRejectsInconsistentTotal`、`TestCacheUsageProjectionRejectsMissingSourceWhenAvailable`、`TestCacheUsageProjectionRejectsOverflow`、provider terminal Stream cache snapshot tests、`tool/diagnosticsreplay/request_projection_test.go::TestProviderRequestProjectionReplayAcceptsHistoricalFixtureWithoutCacheUsage` |
| Provider Request Projection Gate Path | `scripts/check-provider-request-projection-contract.sh` | `scripts/check-provider-request-projection-contract.ps1` |
| Provider Context/Cache Drift Admission Evidence Model | `model/conformance/provider_context_cache_evidence_test.go::TestProviderContextCacheEvidenceCanonicalDigestIsDeterministic`、`model/conformance/provider_context_cache_evidence_test.go::TestProviderContextCacheEvidenceVerdictPrioritizesDriftThenInsufficient` | `model/conformance/provider_context_cache_evidence_test.go::TestProviderContextCacheEvidenceRejectsUnknownVersionDuplicateAndPrivacy`、`model/conformance/provider_context_cache_evidence_test.go::TestProviderContextCacheEvidencePerformanceBoundaries` |
| Provider Context/Cache Drift Admission Evidence Replay (`provider_context_cache_evidence.v1`) | `tool/diagnosticsreplay/provider_context_cache_evidence_fixture_test.go::TestProviderContextCacheEvidenceFixtureCoversThreeProvidersAndIsBounded`、`tool/diagnosticsreplay/provider_context_cache_evidence_test.go::TestReplayProviderContextCacheEvidenceIsDeterministicAndThreeState` | `tool/diagnosticsreplay/provider_context_cache_evidence_fixture_test.go::TestProviderContextCacheEvidencePrivacyFixtureFailsFast`、`tool/diagnosticsreplay/provider_context_cache_evidence_test.go::TestReplayProviderContextCacheEvidenceRejectsReferenceMismatchAndRecordedDrift` |
| Provider Context/Cache Drift Admission Boundary | `tool/contributioncheck/provider_context_cache_admission_test.go::TestAdmitProviderContextCacheEvidenceRoutesOnlyConfirmedDriftReviewOnly` | `tool/contributioncheck/provider_context_cache_evidence_gate_test.go::TestProviderContextCacheEvidenceGateScriptsStayPairedAndOffline` |
| Provider Context/Cache Drift Admission Gate Path | `scripts/check-provider-context-cache-evidence-contract.sh` | `scripts/check-provider-context-cache-evidence-contract.ps1` |
| Derived Budget Projection Contract (`budget_projection.v1`) | `context/budgetprojection/projection_test.go::TestDeriveBudgetProjectionIsDeterministicAndComplete`、`context/budgetprojection/projection_test.go::TestDeriveBudgetProjectionKeepsAbsentDimensionsNullable` | `context/budgetprojection/projection_test.go::TestClassifyBudgetProjectionRejectsUnboundedNotes`、`context/budgetprojection/projection_test.go::TestDerivePressureLevelBoundaries` |
| Derived Budget Projection Benchmark | `context/budgetprojection/benchmark_test.go::TestEvaluateBudgetBenchmarkIsDeterministic`、`context/budgetprojection/benchmark_test.go::TestEvaluateBudgetBenchmarkUtilizationIsStablyOrdered` | `context/budgetprojection/benchmark_test.go::TestEvaluateBudgetBenchmarkRejectsOverflow`、`context/budgetprojection/benchmark_test.go::TestValidateBudgetBenchmarkDetectsMetricMismatchAndRecoveryDrift` |
| Derived Budget Projection Replay Fixture (`budget_projection.v1`) | `tool/diagnosticsreplay/budget_projection_test.go::TestReplayBudgetProjectionFixtureFile` | `tool/diagnosticsreplay/budget_projection_test.go::TestReplayBudgetProjectionRejectsDrift`、`tool/diagnosticsreplay/budget_projection_test.go::TestReplayBudgetProjectionIgnoresUnknownFields` |
| Derived Budget Projection Boundary Guard | `tool/contributioncheck/budget_projection_boundary_test.go::TestBudgetProjectionContractBoundary` | `tool/contributioncheck/budget_projection_boundary_test.go::TestBudgetProjectionContractBoundary` |
| Derived Budget Projection Gate Path | `scripts/check-budget-aware-context-projection-contract.sh` | `scripts/check-budget-aware-context-projection-contract.ps1` |
| Sandbox Adapter Manifest/Profile-Pack Core Validation| `adapter/manifest/manifest_test.go::TestParseSandboxManifestCompleteMetadata` | `adapter/manifest/manifest_test.go::TestActivateSandboxManifestSessionModeUnsupportedFailFast` |
| Sandbox Adapter Conformance Backend/Capability/Session Matrix| `integration/adapterconformance/sandbox_matrix_test.go::TestSandboxAdapterConformanceMainstreamBackendMatrixLinux` | `integration/adapterconformance/sandbox_matrix_test.go::TestSandboxAdapterConformanceSessionLifecycle` |
| Sandbox Adapter Replay Sandbox Track + Mixed Compatibility| `integration/adaptercontractreplay/replay_test.go::TestReplayContractSandboxProfilePackTrack` | `integration/adaptercontractreplay/replay_test.go::TestReplayContractMixedTracksBackwardCompatible` |
| Sandbox Adapter Readiness Finding Mapping| `runtime/config/readiness_test.go::TestManagerReadinessPreflightSandboxAdapterProfileMissingStrictMapping` | `runtime/config/readiness_test.go::TestManagerReadinessPreflightSandboxAdapterBackendUnsupportedAndHostMismatch` |
| Sandbox Adapter Conformance Gate Path| `scripts/check-sandbox-adapter-conformance-contract.sh` | `scripts/check-sandbox-adapter-conformance-contract.ps1` |
| Memory Manifest Compatibility Core Validation| `adapter/manifest/manifest_test.go::TestParseMemoryManifestCompleteMetadata` | `adapter/manifest/manifest_test.go::TestActivateMemoryManifestRequiredOperationMissingFailFast` |
| Memory Adapter Conformance Matrix| `integration/adapterconformance/memory_matrix_test.go::TestMemoryAdapterConformanceMainstreamProfileMatrix` | `integration/adapterconformance/memory_matrix_test.go::TestMemoryAdapterConformanceFallbackDriftClassification` |
| Memory Replay Fixture + Drift Guard| `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureSuccessAndDeterministicOutput` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Memory Contract Gate| `scripts/check-memory-contract-conformance.sh` | `scripts/check-memory-contract-conformance.ps1` |
| Memory Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Observability Export + Bundle Recorder/Store Contract| `observability/event/runtime_recorder_test.go::TestRuntimeRecorderAutoGeneratesObservabilityDiagnosticsBundleSuccess`、`runtime/diagnostics/store_test.go::TestStoreRunObservabilityAdditiveFieldsPersistAndReplayIdempotent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderAutoGeneratesObservabilityDiagnosticsBundleFailureReason`、`runtime/diagnostics/store_test.go::TestStoreRunObservabilityAdditiveFieldsBoundedCardinality` |
| Observability Export + Bundle Run/Stream Equivalence| `integration/observability_export_bundle_contract_test.go::TestObservabilityExportBundleContractRunStreamSemanticEquivalenceSuccess` | `integration/observability_export_bundle_contract_test.go::TestObservabilityExportBundleContractRunStreamBundleFailureTaxonomyEquivalent` |
| Observability Export + Bundle Gate Path| `scripts/check-observability-export-and-bundle-contract.sh` | `scripts/check-observability-export-and-bundle-contract.ps1` |
| ReAct Loop + Tool Calling Parity Run/Stream 主链路| `integration/react_loop_parity_contract_test.go::TestReactLoopRunStreamParityIntegrationContract` | `core/runner/runner_test.go::TestRunAndStreamToolCallLimitFailFast` |
| ReAct Readiness + Admission 准入等价| `integration/runtime_react_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionReactBlockedDenyRunStreamEquivalentAndNoSideEffects` | `integration/runtime_react_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionReactDegradedPolicyMappingRunStreamEquivalent` |
| ReAct Sandbox Consistency| `integration/sandbox_execution_isolation_contract_test.go::TestSandboxExecutionIsolationContractReactActionResolutionRunStreamParity` | `integration/sandbox_execution_isolation_contract_test.go::TestSandboxExecutionIsolationContractReactCapabilityMismatchRunStreamParity` |
| ReAct Replay Fixture (`react.v1`)| `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureSuccessAndDeterministicOutput` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| ReAct Contract Gate| `scripts/check-react-contract.sh` | `scripts/check-react-contract.ps1` |
| ReAct Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::react-contract-gate` | `.github/workflows/ci.yml::react-contract-gate` |
| ReAct Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Sandbox Egress + Allowlist Readiness/Admission| `integration/runtime_readiness_admission_contract_test.go::TestRuntimeReadinessAdmissionContractAdapterAllowlistMissingEntryRunStreamParity` | `runtime/config/readiness_test.go::TestManagerReadinessAdmissionAdapterAllowlistMissingEntryDeny` |
| Sandbox Egress + Allowlist Conformance Matrix| `integration/adapterconformance/sandbox_matrix_test.go::TestSandboxAdapterConformanceEgressPolicyMatrix`、`integration/adapterconformance/sandbox_matrix_test.go::TestSandboxAdapterConformanceAllowlistActivationMatrix` | `integration/adapterconformance/sandbox_matrix_test.go::TestSandboxAdapterConformanceAllowlistTaxonomyDriftClassification` |
| Sandbox Egress + Allowlist Replay (`sandbox_egress.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestReplayContractSandboxEgressAllowlistFixture` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Sandbox Egress + Allowlist Gate| `scripts/check-sandbox-egress-allowlist-contract.sh` | `scripts/check-sandbox-egress-allowlist-contract.ps1` |
| Sandbox Egress + Allowlist Gate CI Required-Check 候选| `.github/workflows/ci.yml::sandbox-egress-allowlist-gate` | `.github/workflows/ci.yml::sandbox-egress-allowlist-gate` |
| Sandbox Egress + Allowlist Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Policy Precedence + Decision Trace Cross-Layer Matrix| `runtime/config/policy_precedence_test.go::TestEvaluateRuntimePolicyDecisionDenyPrecedence` | `runtime/config/policy_precedence_test.go::TestEvaluateRuntimePolicyDecisionSameStageTieBreakDeterministic` |
| Policy Precedence + Decision Trace Run/Stream Parity| `core/runner/runner_test.go::TestActionGateRunAndStreamDenySemanticsEquivalent` | `core/runner/runner_test.go::TestActionGateRunAndStreamTimeoutSemanticsEquivalent` |
| Policy Precedence + Decision Trace Replay (`policy_stack.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestReplayContractPolicyPrecedenceFixture` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Policy Precedence + Decision Trace Gate| `scripts/check-policy-precedence-contract.sh` | `scripts/check-policy-precedence-contract.ps1` |
| Policy Precedence + Decision Trace Gate CI Required-Check 候选| `.github/workflows/ci.yml::policy-precedence-gate` | `.github/workflows/ci.yml::policy-precedence-gate` |
| Policy Precedence + Decision Trace Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Memory Scope/Search/Lifecycle Replay Fixture (`memory_scope.v1`/`memory_search.v1`/`memory_lifecycle.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractFixtureSuite` | `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractDriftGuardFailFast` |
| Memory Scope/Search/Lifecycle Mixed Compatibility| `integration/primary_reason_arbitration_replay_contract_test.go::TestReplayContractMixedPolicyPrecedenceReactSandboxEgressCompatibility` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractArbitrationMixedSandboxRolloutMemoryReactSandboxEgressCompatibility` |
| Memory Scope/Search Contract Gate| `scripts/check-memory-scope-and-search-contract.sh` | `scripts/check-memory-scope-and-search-contract.ps1` |
| Memory Scope/Search Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::memory-scope-search-gate` | `.github/workflows/ci.yml::memory-scope-search-gate` |
| Memory Scope/Search Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Runtime Budget + Admission Gate Assertion| `scripts/check-runtime-budget-admission-contract.sh` | `scripts/check-runtime-budget-admission-contract.ps1` |
| Runtime Budget + Admission CI Required-Check 候选| `.github/workflows/ci.yml::runtime-budget-admission-gate` | `.github/workflows/ci.yml::runtime-budget-admission-gate` |
| Runtime Budget + Admission Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Tracing + Eval Replay Fixture (`otel_semconv.v1`/`agent_eval.v1`/`agent_eval_distributed.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestReplayContractTracingEvalFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractTracingEvalDriftClassification` |
| Tracing + Eval Interop Gate| `scripts/check-agent-eval-and-tracing-interop-contract.sh` | `scripts/check-agent-eval-and-tracing-interop-contract.ps1` |
| Tracing + Eval Interop Gate CI Required-Check 候选| `.github/workflows/ci.yml::agent-eval-tracing-interop-gate` | `.github/workflows/ci.yml::agent-eval-tracing-interop-gate` |
| Tracing + Eval Interop Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Hooks + Middleware/Skill Replay Fixtures| `integration/primary_reason_arbitration_replay_contract_test.go::TestReplayContractHooksMiddlewareFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractHooksMiddlewareDriftClassification` |
| Hooks + Middleware Contract Gate| `scripts/check-hooks-middleware-contract.sh` | `scripts/check-hooks-middleware-contract.ps1` |
| Hooks + Middleware Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::hooks-middleware-contract-gate` | `.github/workflows/ci.yml::hooks-middleware-contract-gate` |
| Hooks + Middleware Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| State/Session Snapshot Replay Fixture (`state_session_snapshot.v1`)| `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureSuccessAndDeterministicOutput` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| State/Session Snapshot Contract Gate| `scripts/check-state-snapshot-contract.sh` | `scripts/check-state-snapshot-contract.ps1` |
| State/Session Snapshot Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::state-snapshot-contract-gate` | `.github/workflows/ci.yml::state-snapshot-contract-gate` |
| State/Session Snapshot Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| ReAct Plan Notebook + Hook Run/Stream Parity| `core/runner/react_plan_hook_runner_test.go::TestReactPlanHookRunStreamParityAndContext` | `core/runner/react_plan_hook_runner_test.go::TestReactPlanHookFailFastStopsRunAndStream` |
| ReAct Plan Notebook Replay Fixture (`react_plan_notebook.v1`)| `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureSuccessAndDeterministicOutput` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| ReAct Plan Notebook Contract Gate| `scripts/check-react-plan-notebook-contract.sh` | `scripts/check-react-plan-notebook-contract.ps1` |
| ReAct Plan Notebook Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::react-plan-notebook-gate` | `.github/workflows/ci.yml::react-plan-notebook-gate` |
| ReAct Plan Notebook Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Context JIT Organization Replay Fixture (`context_reference_first.v1`/`context_isolate_handoff.v1`/`context_edit_gate.v1`/`context_relevance_swapback.v1`/`context_lifecycle_tiering.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractFixtureSuite` | `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractDriftGuardFailFast` |
| Context JIT Organization Contract Gate| `scripts/check-context-jit-organization-contract.sh` | `scripts/check-context-jit-organization-contract.ps1` |
| Context JIT Organization Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::context-jit-organization-contract-gate` | `.github/workflows/ci.yml::context-jit-organization-contract-gate` |
| Context JIT Organization Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Context Compression Production Replay Fixture (`context_compression_production.v1`)| `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractContextCompressionProductionFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractContextCompressionProductionDriftClassification` |
| Context Compression Production Benchmark Regression Gate| `scripts/check-context-production-hardening-benchmark-regression.sh` | `scripts/check-context-production-hardening-benchmark-regression.ps1` |
| Context Compression Production Contract Gate| `scripts/check-context-compression-production-contract.sh` | `scripts/check-context-compression-production-contract.ps1` |
| Context Compression Runtime Handoff Contract Gate| `scripts/check-context-handoff-contract.sh` | `scripts/check-context-handoff-contract.ps1` |
| Context Compression Runtime Handoff Run/Stream Event Parity| `core/runner/runner_test.go::TestContextHandoffEmissionIsRunStreamEquivalent` | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderRecordsContextHandoffEvent` |
| Context Compression Production Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::context-compression-production-contract-gate` | `.github/workflows/ci.yml::context-compression-production-contract-gate` |
| Context Compression Production Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Context Compression Production Additive Diagnostics Mapping| `core/runner/runner_test.go::TestRunFinishedPayloadIncludesContextCompressionProductionAdditiveFields` | `runtime/diagnostics/store_test.go::TestStoreRunContextJITAdditiveFieldsPersistAndReplayIdempotent` |
| Realtime Protocol + Interrupt/Resume Run/Stream Parity| `core/runner/realtime_runner_contract_test.go::TestRealtimeRunStreamResumeParityAndIdempotency` | `core/runner/realtime_runner_contract_test.go::TestRealtimeRunStreamInvalidResumeClassificationParity` |
| Realtime Protocol Replay Fixture (`realtime_event_protocol.v1`)| `integration/primary_reason_arbitration_replay_contract_test.go::TestPrimaryReasonArbitrationReplayContractFixtureSuite` | `tool/diagnosticsreplay/arbitration_test.go::TestReplayContractPrimaryReasonArbitrationFixtureDriftClassification` |
| Realtime Protocol Contract Gate| `scripts/check-realtime-protocol-contract.sh` | `scripts/check-realtime-protocol-contract.ps1` |
| Realtime Protocol Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::realtime-protocol-contract-gate` | `.github/workflows/ci.yml::realtime-protocol-contract-gate` |
| Embedded Host Command/Response/Correlation Contract| `host/coordinator_contract_test.go::TestProjectionCompleteRemainsCriticalUnderDropWithRecord`、`host/coordinator_contract_test.go::TestNonCriticalDeliveryReleasesDeadlineAfterWrite`、`host/facts_contract_test.go::TestProjectionDropWithRecordRecordsLowPriorityQueueDrop`、`host/facts_contract_test.go::TestProjectionRecordedDropEligibilityRequiresSourceDeltaAndSink`、`host/runtime_recorder_integration_test.go::TestRuntimeRecorderSinkPersistsRecordedProjectionDrop`、`host/jsonl/*_test.go`、`tool/diagnosticsreplay/host_transcript_test.go` | source-declared Realtime delta drop、critical complete、delivery deadline cleanup、RuntimeRecorder drop persistence，以及重复/迟到/断连/背压场景 |
| Embedded Host Transcript Replay Fixture| `tool/diagnosticsreplay/host_transcript_test.go::TestHostTranscriptFixtureCoversFirstProfileScenarios` | `tool/diagnosticsreplay/host_transcript_test.go::TestHostTranscriptFixtureRejectsParityDrift` |
| Embedded Host Contract Gate| `scripts/check-embedded-host-contract.sh` | `scripts/check-embedded-host-contract.ps1` |
| Embedded Host Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Realtime Protocol Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Agent Runtime Protocol Object/State Contract| `core/types/protocol_test.go::Test(ProtocolReferences|RunLifecycle|RetryCreates|RecoverableStepOutcome)` | `core/types/protocol.go` |
| Agent Runtime Protocol Source Mapping| `core/runner/runner_test.go::TestRunAndStreamProtocolProjectionSemanticEquivalence` | `orchestration/workflow/protocol_test.go::TestProtocolStepFromWorkflowStepPreservesCorrelation`、`orchestration/teams/protocol_test.go::TestProtocolStepFromTeamTaskPreservesCorrelation`、`orchestration/scheduler/protocol_test.go::TestProtocolStepFromSchedulerAttemptPreservesCorrelation`、`a2a/protocol_test.go::TestProtocolRefsFromA2ATaskPreserveCorrelation` |
| Agent Runtime Protocol Artifact/Checkpoint Lineage| `core/types/protocol_test.go::TestArtifactReferenceProjectsDeferredHandoffArtifact` | `orchestration/snapshot/protocol_test.go::TestProtocolCheckpointRefFromManifestPreservesDigestAndSource` |
| Agent Runtime Protocol Replay Fixture (`agent_runtime_protocol.v1`)| `integration/agent_runtime_protocol_contract_test.go::TestAgentRuntimeProtocolReplayFixtureSuccess` | `tool/diagnosticsreplay/protocol_test.go::TestEvaluateProtocolFixtureDetectsMappingDrift` |
| Agent Runtime Protocol Contract Gate| `scripts/check-agent-runtime-protocol-contract.sh` | `scripts/check-agent-runtime-protocol-contract.ps1` |
| Agent Runtime Protocol Contract Gate CI Required-Check 候选| `.github/workflows/ci.yml::agent-runtime-protocol-contract-gate` | `.github/workflows/ci.yml::agent-runtime-protocol-contract-gate` |
| Agent Runtime Protocol Contract Gate Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Agent Runtime Protocol Capability/Profile/Context/Action/Admission Projection | `core/types/protocol_test.go::TestProtocolDescriptorNegotiatesCapabilities`、`core/types/protocol_test.go::TestProtocolDescriptorForSourcePreservesOwnership`、`core/types/protocol_test.go::TestProjectProtocolSessionContextClonesReferencesAndMetadata`、`core/types/protocol_test.go::TestConcurrentRunAdmissionValidatesPolicyOutcomePairs` | `core/types/protocol_test.go::TestProtocolDescriptorActionsDoNotImplyAuthorization`、`integration/agent_runtime_protocol_projection_test.go::TestAgentRuntimeProtocolSourceDescriptorsAreOptInAndOwned` |
| Agent Runtime Protocol Descriptor/Context/Admission Replay Drift | `tool/diagnosticsreplay/protocol_test.go::TestEvaluateProtocolFixturePreservesDescriptorContextAndAdmissionParity`、`integration/agent_runtime_protocol_contract_test.go::TestAgentRuntimeProtocolReplayFixtureDriftTaxonomy` | `tool/diagnosticsreplay/protocol_test.go::TestEvaluateProtocolFixtureClassifiesProfileDrift` |
| Agent Runtime Protocol Diagnostics/OTel Correlation | `observability/event/runtime_recorder_test.go::TestRuntimeRecorderParsesAgentRuntimeProtocolAdditiveFields`、`observability/trace/semconv_test.go::TestProtocolDecisionAttributesPreserveAdditiveCorrelation` | `docs/runtime-config-diagnostics.md` |
| Checkpoint History/Workspace Provenance Projection | `core/types/protocol_test.go::TestCheckpointHistoryAndWorkspaceProvenanceValidation`、`orchestration/snapshot/protocol_test.go::TestProtocolCheckpointRefWithProvenanceProjectsRecoveryContext`、`orchestration/composer/protocol_provenance_test.go::TestProtocolCheckpointRefForRestorePreservesSourceContext` | `core/types/protocol.go::ValidateCheckpointHistory`、`core/types/protocol.go::ValidateWorkspaceIntegrity` |
| Checkpoint Provenance Replay Fixture | `tool/diagnosticsreplay/protocol_test.go::TestEvaluateCheckpointProvenanceFixture`、`tool/diagnosticsreplay/protocol_test.go::TestEvaluateCheckpointProvenanceFixtureDetectsWorkspaceDrift` | `tool/diagnosticsreplay/testdata/agent_runtime_protocol_checkpoint_provenance_success_input.json`、`tool/diagnosticsreplay/testdata/agent_runtime_protocol_checkpoint_provenance_workspace_drift_input.json` |
| Checkpoint Provenance Contract Gate | `scripts/check-agent-runtime-protocol-contract.sh` | `scripts/check-agent-runtime-protocol-contract.ps1` |
| Durable Runtime Event-Stream Binding Projection/Run-Stream Parity | `core/types/event_stream_binding_test.go::TestProjectEventStreamBindingDeduplicatesHandoffOverlap`、`core/runner/event_stream_binding_test.go::TestRealtimeRunAndStreamBindingProjectionParity` | `core/runner/event_stream_binding_test.go::TestRealtimeEventStreamBindingIsPureAndDoesNotOwnControlPlaneState` |
| Durable Runtime Event-Stream Binding Replay Fixture | `integration/agent_runtime_protocol_contract_test.go::TestAgentRuntimeProtocolReplayFixtureEventStreamBindingSuite`、`tool/diagnosticsreplay/protocol_test.go::TestEvaluateProtocolFixturePreservesEventStreamBindingParity` | `tool/diagnosticsreplay/protocol_test.go::TestEvaluateProtocolFixtureClassifiesEventStreamBindingDrift` |
| Durable Runtime Event-Stream Binding Diagnostics/OTel | `observability/event/event_stream_binding_test.go::TestRuntimeRecorderParsesBoundedEventStreamBindingFields`、`observability/trace/semconv_test.go::TestEventStreamBindingAttributesAreBoundedAndNullable` | `runtime/diagnostics/event_stream_binding_test.go::TestRunRecordRoundTripsNullableEventStreamBindingFields` |
| Durable Runtime Event-Stream Binding Contract Gates | `scripts/check-agent-runtime-protocol-contract.sh` | `scripts/check-agent-runtime-protocol-contract.ps1` |
| Event Stream Terminal Recovery Projection | `core/types/event_stream_terminal_recovery_test.go`、`core/runner/event_stream_terminal_recovery_test.go` | `integration/event_stream_terminal_recovery_contract_test.go` |
| Event Stream Terminal Recovery Replay Fixture | `tool/diagnosticsreplay/event_stream_terminal_recovery_test.go` | `tool/diagnosticsreplay/testdata/event_stream_terminal_recovery.json` |
| Event Stream Terminal Recovery Contract Gate | `scripts/check-runtime-event-stream-terminal-recovery-contract.sh` | `scripts/check-runtime-event-stream-terminal-recovery-contract.ps1` |
| Tool Lifecycle Projection and Failure Isolation | `core/types/tool_lifecycle_test.go`、`tool/local/registry_test.go::TestDispatcherProjectsToolLifecycleForSuccessValidationAndPanic` | `tool/local/registry_test.go` 中 panic/timeout/retry/sandbox/middleware suites |
| Tool Lifecycle Replay Fixture | `tool/diagnosticsreplay/tool_lifecycle_test.go::TestParseToolLifecycleReplayJSONNormalizesStagesAndOrder` | `tool/diagnosticsreplay/tool_lifecycle_test.go::TestParseToolLifecycleReplayJSONRejectsStageDrift` |
| Tool Lifecycle Failure Isolation Contract Gate | `scripts/check-tool-lifecycle-failure-isolation-contract.sh` | `scripts/check-tool-lifecycle-failure-isolation-contract.ps1` |
| Pre-1 Governance Docs Consistency| `tool/contributioncheck/governance_docs_test.go::TestPre1GovernanceDocsConsistency` | `tool/contributioncheck/governance_docs_test.go::TestValidatePre1GovernanceDocsDetectsStageConflict` |
| Pre-1 Governance Gate Path| `scripts/check-docs-consistency.sh` | `scripts/check-docs-consistency.ps1` |
| Pre-1 Governance Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Status Parity Governance| `tool/contributioncheck/status_parity_test.go::TestReleaseStatusParityDocsConsistency` | `tool/contributioncheck/status_parity_test.go::TestValidateStatusParityDetectsConflict` |
| OpenSpec Roadmap Status Consistency Governance| `tool/contributioncheck/governance_automation_test.go::TestValidateRoadmapStatusConsistencyPass` | `tool/contributioncheck/governance_automation_test.go::TestValidateRoadmapStatusConsistencyDetectsDrift` |
| OpenSpec Roadmap Status Consistency Gate Path| `scripts/check-openspec-roadmap-status-consistency.sh` | `scripts/check-openspec-roadmap-status-consistency.ps1` |
| OpenSpec Roadmap Status Consistency Docs Path| `scripts/check-docs-consistency.sh` | `scripts/check-docs-consistency.ps1` |
| OpenSpec Roadmap Status Consistency CI Required-Check 候选| `.github/workflows/ci.yml::openspec-roadmap-status-consistency-gate` | `.github/workflows/ci.yml::openspec-roadmap-status-consistency-gate` |
| Provider/Model Capability Catalog and Credential Preflight| `model/catalog/catalog_test.go`、`model/catalog/admission_test.go`、`runtime/config/*provider_catalog*_test.go` | `scripts/check-provider-model-capability-contract.sh`、`scripts/check-provider-model-capability-contract.ps1` |
| Provider/Model Admission Replay and Diagnostics Parity| `tool/diagnosticsreplay/*provider_model*_test.go`、`observability/event/*provider_model*_test.go` | `scripts/check-provider-model-capability-contract.sh`、`scripts/check-provider-model-capability-contract.ps1` |
| Model Catalog Routing Admission Audit (`model_catalog_routing_admission.v1`)| `model/catalog/routing_admission_test.go`、`tool/diagnosticsreplay/model_catalog_routing_admission_test.go`、`tool/contributioncheck/model_catalog_routing_admission_boundary_test.go` | `scripts/check-model-catalog-routing-admission-contract.sh`、`scripts/check-model-catalog-routing-admission-contract.ps1` |
| Model Route Intent Admission Evidence (`model_route_intent_admission.v1`)| `model/catalog/route_intent_test.go`、`tool/diagnosticsreplay/model_route_intent_admission_test.go`、`tool/contributioncheck/model_route_intent_admission_boundary_test.go` | `scripts/check-model-route-intent-admission-contract.sh`、`scripts/check-model-route-intent-admission-contract.ps1` |
| Proposal Example Impact Declaration Governance| `tool/contributioncheck/governance_automation_test.go::TestValidateProposalExampleImpactDeclarationPass` | `tool/contributioncheck/governance_automation_test.go::TestValidateProposalExampleImpactDeclarationInvalidValue` |
| Proposal Example Impact Declaration Gate Path| `scripts/check-openspec-example-impact-declaration.sh` | `scripts/check-openspec-example-impact-declaration.ps1` |
| Proposal Example Impact Declaration Quality Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Proposal Example Impact Declaration CI Required-Check 候选| `.github/workflows/ci.yml::openspec-example-impact-declaration-gate` | `.github/workflows/ci.yml::openspec-example-impact-declaration-gate` |
| Core Module README Richness| `tool/contributioncheck/module_readme_richness_test.go::TestCoreModuleReadmeRichnessBaseline` | `tool/contributioncheck/module_readme_richness_test.go::TestValidateCoreModuleReadmeRichnessDetectsMissingSection` |
| Status Parity + README Richness Gate Path| `scripts/check-docs-consistency.sh` | `scripts/check-docs-consistency.ps1` |
| PowerShell Gate Fail-Fast Governance Strict Helper Guard| `tool/contributioncheck/powershell_gate_test.go::TestPowerShellGateScriptsUseStrictNativePath` | `tool/contributioncheck/powershell_gate_test.go::TestPowerShellQualityGateGovernanceWarnExceptionOnly` |
| PowerShell Gate Fail-Fast Governance Gate Path| `scripts/check-quality-gate.sh` | `scripts/check-quality-gate.ps1` |
| Status Parity Convergence Gate Path| `scripts/check-docs-consistency.sh` | `scripts/check-docs-consistency.ps1` |
| R4 Shared Contract Freeze Gate| `tool/contributioncheck/multi_agent_contract_test.go::TestMultiAgentSharedContractSnapshotPass` | `tool/contributioncheck/multi_agent_contract_test.go::TestValidateMultiAgentSharedContractDetectsViolations` |
| Context Pressure Semantic Embedding Adapter E3| `context/assembler/assembler_test.go::TestAssemblerContextPressureSemanticCompactionHybridScoreUsesCosineWeight` | `context/assembler/assembler_test.go::TestAssemblerContextPressureSemanticCompactionEmbeddingFailureFailFast` |
| Context Pressure Reranker And Tuning E4| `context/assembler/assembler_test.go::TestAssemblerContextPressureRerankerBestEffortFallback` | `context/assembler/assembler_test.go::TestAssemblerContextPressureRerankerFailFast` |
| Context Pressure Threshold Governance E5| `context/assembler/assembler_test.go::TestAssemblerContextPressureRerankerGovernanceEnforceVsDryRun` | `context/assembler/assembler_test.go::TestAssemblerContextPressureRerankerGovernanceModeFailurePolicy` |
| Context Pressure Governance Run/Stream Equivalence E5| `core/runner/runner_test.go::TestRunAndStreamContextPressureGovernanceSemanticsEquivalent` | `context/assembler/assembler_test.go::TestAssemblerContextPressureRerankerGovernanceRolloutMatchDeterministic` |
| Context Pressure Threshold Tuning Toolkit E4| `context/assembler/threshold_tuning_test.go::TestRunThresholdTuningProducesDeterministicRecommendation` | `context/assembler/threshold_tuning_test.go::TestRunThresholdTuningRejectsUnsupportedSchema` |

## Agent Mode Example Pack Mapping

## Extension Initialization Order (`extension_init_order.v1`)

- Contract: `extension/initorder/initorder.go`, `extension/initorder/README.md`
- Contract tests: `extension/initorder/initorder_test.go`（canonical order、extension-before-trust、tools-before-activation、missing、duplicate、unknown、version、digest）
- Architecture audit: `docs/architecture/extension-initialization-order.md`

## Tool Surface Projection (`tool_surface_projection.v1`)

- Contract and policy: `tool/surfaceprojection/projection.go`, `tool/surfaceprojection/README.md`
- Contract tests: `tool/surfaceprojection/projection_test.go`（deny/allow、deferred overflow、determinism、admission、duplicate、version、bounds）
- Offline example: `examples/tool-surface-projection/main.go`, `examples/tool-surface-projection/README.md`

## Tool Schema Projection Readiness (`tool_schema_projection_readiness.v1`)

- Contract model and normalization: `tool/schemaaudit/readiness.go`, `tool/schemaaudit/readiness_test.go`
- Replay fixture and drift/parity checks: `tool/diagnosticsreplay/tool_schema_projection_readiness.go`, `tool/diagnosticsreplay/tool_schema_projection_readiness_test.go`, `tool/diagnosticsreplay/testdata/tool_schema_projection_readiness.v1.json`
- Negative/privacy/overflow fixtures: `tool/diagnosticsreplay/testdata/tool_schema_projection_readiness_overflow.json`, `tool/diagnosticsreplay/testdata/tool_schema_projection_readiness_privacy.json`
- Boundary governance: `tool/contributioncheck/tool_schema_projection_readiness_boundary_test.go`
- Dedicated contract gate: `scripts/check-tool-schema-projection-readiness-contract.sh` / `scripts/check-tool-schema-projection-readiness-contract.ps1`
- Quality gate ownership: `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1`
- Scope boundary: offline, provider-neutral, admitted-subset-only; no runtime selector, ModelRequest/provider projection, registry, marketplace, dynamic download, credential store, or RuntimeRecorder write.

## Eval First-Error Attribution / Trajectory Boundary

- Contract model and normalization: `runtime/evalcontract/first_error_attribution_test.go::TestNormalizeFirstErrorAttributionCanonicalizesFirstErrorAndBoundary`, `runtime/evalcontract/first_error_comparison_test.go::TestCompareFirstErrorAttributionClassifiesEachSemanticDrift`
- Negative/privacy/side-effect coverage: `runtime/evalcontract/first_error_attribution_test.go`, `runtime/evalcontract/first_error_guard_test.go`
- Replay fixture and drift taxonomy: `tool/diagnosticsreplay/first_error_attribution_test.go`, `tool/diagnosticsreplay/testdata/eval_first_error_attribution.v1.json`, `tool/diagnosticsreplay/testdata/eval_first_error_attribution_semantic_drift.json`, `tool/diagnosticsreplay/testdata/eval_first_error_attribution_memory_application.json`, `tool/diagnosticsreplay/testdata/eval_first_error_attribution_privacy_violation.json`
- Dedicated gate: `scripts/check-eval-first-error-attribution-contract.sh` / `scripts/check-eval-first-error-attribution-contract.ps1`
- Quality gate ownership: `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1`

## Session History / Checkpoint / Replay Contract

- Projection and validation: `core/types/session_history_test.go`, `core/types/protocol_test.go`
- Snapshot pre-restore association: `orchestration/snapshot/session_history_restore_test.go`
- Replay fixture and drift/side-effect checks: `tool/diagnosticsreplay/session_history_test.go`, `tool/diagnosticsreplay/testdata/session_history_checkpoint_replay.json`
- Dedicated gate: `scripts/check-session-history-checkpoint-replay-contract.sh` / `scripts/check-session-history-checkpoint-replay-contract.ps1`
- Quality gate ownership: `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1`

- Matrix entrypoint: `examples/agent-modes/MATRIX.md`
- Unified example root: `examples/agent-modes/`
- Pattern coverage gate: `scripts/check-agent-mode-pattern-coverage.sh` / `scripts/check-agent-mode-pattern-coverage.ps1`
- Examples smoke gate: `scripts/check-agent-mode-examples-smoke.sh` / `scripts/check-agent-mode-examples-smoke.ps1`
- Real runtime semantic gate: `scripts/check-agent-mode-real-runtime-semantic-contract.sh` / `scripts/check-agent-mode-real-runtime-semantic-contract.ps1`
- README runtime sync gate: `scripts/check-agent-mode-readme-runtime-sync-contract.sh` / `scripts/check-agent-mode-readme-runtime-sync-contract.ps1`
- Anti-template gate: `scripts/check-agent-mode-anti-template-contract.sh` / `scripts/check-agent-mode-anti-template-contract.ps1`
- Doc-first delivery gate: `scripts/check-agent-mode-doc-first-delivery-contract.sh` / `scripts/check-agent-mode-doc-first-delivery-contract.ps1`
- Smoke stability governance gate: `scripts/check-agent-mode-smoke-stability-governance.sh` / `scripts/check-agent-mode-smoke-stability-governance.ps1`
- Migration playbook consistency gate: `scripts/check-agent-mode-migration-playbook-consistency.sh` / `scripts/check-agent-mode-migration-playbook-consistency.ps1`
- Legacy TODO cleanup gate: `scripts/check-agent-mode-legacy-todo-cleanup.sh` / `scripts/check-agent-mode-legacy-todo-cleanup.ps1`
- CI required-check candidates: `.github/workflows/ci.yml::agent-mode-examples-smoke-gate` / `.github/workflows/ci.yml::agent-mode-real-runtime-semantic-gate` / `.github/workflows/ci.yml::agent-mode-readme-runtime-sync-gate`
- Quality gate path: `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1`

## 使用方式

## Terminal Outcome Taxonomy

- Projection/model: `core/types/terminal_outcome_test.go`、`core/runner/runner_test.go`
- Tool ownership and panic cleanup: `tool/local/registry_test.go`
- Recovery conflict and phase mapping: `orchestration/composer/recovery_store_test.go`
- Replay fixture and parser compatibility: `tool/diagnosticsreplay/replay_test.go`、`tool/diagnosticsreplay/testdata/terminal_outcomes.json`
- Drift and Run/Stream semantic guards: `integration/terminal_outcome_contract_test.go`
- Dedicated gate: `scripts/check-terminal-outcome-contract.sh` / `scripts/check-terminal-outcome-contract.ps1`
- Quality gate ownership: `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1`

1. 变更完成前，确保以上用例在 `go test ./...` 中通过。
2. 合并前，执行 `go test -race ./...` 验证并发安全基线。
3. 质量门禁脚本执行时应同时包含仓库卫生检查、lint 与安全扫描。
4. 基准回归可执行：`integration/benchmark_test.go::BenchmarkContextStage2ExternalRetrieverTrendAggregation`、`integration/benchmark_test.go::BenchmarkContextPressureSemanticCompactionLatency`、`integration/benchmark_test.go::BenchmarkContextPressureSemanticCompactionLatencyEmbeddingEnabled`、`integration/benchmark_test.go::BenchmarkContextPressureSemanticCompactionLatencyRerankerGovernanceEnabled`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineSyncInvocation`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineAsyncReporting`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineDelayedDispatch`、`integration/benchmark_test.go::BenchmarkMultiAgentMainlineRecoveryReplay`。

## Durable store deployment scope

| Requirement | Implementation evidence |
| --- | --- |
| bounded deployment profile, writer/fence/transaction vocabulary and typed fail-closed errors | `core/types/deployment_scope.go`, `core/types/deployment_scope_test.go` |
| checkpoint claim rejects unsupported scope before mutation | `core/checkpoint/store_test.go::TestCheckpointClaimRejectsUnsupportedDeploymentBeforeMutation` |
| planbridge rejects unsupported deployment before source activation | `orchestration/planbridge/compile_test.go::TestHostExecutionPlanRejectsUnsupportedDeploymentBeforeActivation` |
| reference-only local versus distributed replay and side-effect guard | `tool/diagnosticsreplay/deployment_scope.go`, `tool/diagnosticsreplay/deployment_scope_test.go` |
| explicit owner-store binding, same-host multi-instance fence/CAS, stable identity duplicate/conflict, bounded replay and reconciliation | `core/history/deployment.go`, `core/history/deployment_test.go`, `core/history/testdata/owner_store_deployment.v1.json` |
| owner-store shell/PowerShell deployment gate | `scripts/check-source-history-store-contract.sh`, `scripts/check-source-history-store-contract.ps1` |
| shell/PowerShell quality gates | `scripts/check-durable-store-deployment-scope-contract.sh`, `scripts/check-durable-store-deployment-scope-contract.ps1`, `scripts/check-quality-gate.sh`, `scripts/check-quality-gate.ps1` |

The default file-journal profile is `same_host_single_writer_sequential_reopen`.
An explicit `history.OpenOwnerStore` binding with the file coordinator can
declare `multi_instance` source-owner fenced CAS on the same host. Neither
profile evidences cross-machine coordination, distributed cursor advancement,
atomic external projection, or multi-instance execution-resume claims.



# Host execution plan bridge contract

## Source-owned native event history and cursor replay

`NativeEventHistoryReader` is a read-only source extension. The existing
mailbox owner and explicitly injected runner/child/team/workflow owner journals
supply retained source facts; FileStore persists source-local
identity/sequence/cursor/terminal facts, MemoryStore declares process-local
history, and an unconfigured owner remains explicitly unsupported. Callback
identity is not journal identity, and replay cannot retry/resume/restore
execution or commit an effect.

| Requirement | Evidence |
| --- | --- |
| bounded detached source/cursor/page DTOs and typed errors | `core/types/native_event_history_test.go`, `core/history/journal_test.go` |
| deployable owner-store factory, profile rejection, fresh-process reconciliation, duplicate stable identity and stale writer fencing | `core/history/deployment.go`, `core/history/deployment_test.go` |
| mailbox retention/floor, immutable pages, cursor malformed/foreign/expired/gap/unavailable, FileStore reopen and subprocess restart | `orchestration/mailbox/history_test.go` |
| source-bound manifest facts; durable versus process-local floor; unsupported forms | `orchestration/planbridge/history_capability_test.go` |
| adapter stays callback-only and cannot manufacture history identity | `host/eventadapter/history_boundary_test.go` |
| explicit runner/child/team/workflow owner append and source-local terminal facts | `core/runner/history_test.go`, `orchestration/composer/history_test.go`, `orchestration/teams/history_test.go`, `orchestration/workflow/history_test.go` |
| real-owner source history and Run/Stream correlation/admission parity | `integration/native_event_history_contract_test.go` |
| reference-only capabilities/cursor/terminal/error/drift replay without owner construction | `tool/diagnosticsreplay/native_event_history_test.go`, `integration/native_event_history_replay_contract_test.go`, `integration/testdata/diagnostics-replay/native-event-history/v1/conformance.json` |
| offline callback plus reopened-mailbox example | `examples/native-execution-events/README.md`, `examples/native-execution-events/history.go` |
| shell/PowerShell contract gates and quality wiring | `scripts/check-native-event-history-contract.sh`, `scripts/check-native-event-history-contract.ps1`, `scripts/check-quality-gate.sh`, `scripts/check-quality-gate.ps1` |

The fixture evidence reference is `fixture:native-event-history.v1`. The
dedicated gate checks bounded reference facts, source order/identity, restart
cursor, retention/error outcomes and no-side-effect drift. Existing live-event
gates continue to cover callback projection independently. The
[integration support matrix](guides/integration.md) and [mailbox contract](../orchestration/mailbox/README.md)
define the retention and terminal-recovery limits.

## Current-pin upstream findings and capability evidence

The provenance record is [`docs/upstream/baymax-findings.md`](upstream/baymax-findings.md)
and the Baymax-facing matrix is [`docs/baymax-contract-evidence.md`](baymax-contract-evidence.md).
They are pinned to `v0.0.0-20261103091945-d2e08cd6dc8c`; the older
`v0.0.0-20261022053159-3d0ab5949790` is historical/legacy provenance only.
The matrix keeps execution wiring separate from continuation restore, source
replay/projection reconciliation and provider live-smoke. It records the
same-host boundary, cross-machine and source/projection non-atomic limits,
`recovery-required`, `unsupported`, and `skipped-unconfigured` outcomes. The
dedicated offline gate is
`scripts/check-upstream-findings-current-pin-contract.ps1/.sh`, and both
quality paths execute it. Unsupported capability cells remain fail-closed and
must not be downgraded to direct execution; mailbox lifecycle replay remains
distinct from Agent continuation ownership.

## Spec 1 capability manifest and mailbox_async extension

| Requirement | Evidence |
| --- | --- |
| versioned capability declaration and explicit unsupported dimensions | `orchestration/planbridge/capability_test.go` |
| source-owned binding/outcome, duplicate convergence, delivery/lease/attempt causation and lease-loss/retry/DLQ/timeout | `orchestration/mailbox/host_plan_binding_test.go` |
| manifest-gated mailbox delegation, compile-time plan digest and activation availability rejection | `orchestration/planbridge/mailbox_binding_test.go` |
| real-owner Run/Stream source correlation/terminal parity without a second logical admission | `integration/host_execution_plan_bridge_test.go` |
| rejection before publish/Run on missing manifest or incompatible binding | `orchestration/planbridge/mailbox_binding_test.go` |
| reference-only mailbox manifest/binding/duplicate/lifecycle parity drift | `tool/diagnosticsreplay/mailbox_plan_bridge_test.go`, `tool/diagnosticsreplay/testdata/mailbox_plan_bridge.v1.json` |
| dedicated shell/PowerShell contract gate | `scripts/check-mailbox-plan-bridge-contract.sh`, `scripts/check-mailbox-plan-bridge-contract.ps1` |


| Requirement | Evidence |
| --- | --- |
| bounded descriptor, canonical digest, detached snapshots and native preflight | `orchestration/planbridge/*_test.go`, `orchestration/teams/normalization_test.go`, `orchestration/workflow/preflight_test.go`, `orchestration/scheduler/normalization_test.go` |
| native owner Run/Stream, pause, child isolation and event projection | `integration/host_execution_plan_bridge_test.go` |
| reference-only drift classification | `tool/diagnosticsreplay/host_execution_plan_test.go`, `tool/diagnosticsreplay/testdata/host_execution_plan.v1.json` |
| shell/PowerShell contract and offline example | `scripts/check-host-execution-plan-contract.sh`, `scripts/check-host-execution-plan-contract.ps1`, `examples/host-execution-plan` |

# Application outbox mailbox/scheduler recovery

Source adapter lifecycle evidence is independent of source history/outbox
recovery: `host/sourceadapter/*_test.go` covers immutable source binding,
cursor-after-commit, pending evidence, cooperative abort and file reopen;
`integration/source_adapter_lifecycle_test.go` covers host effect CAS and
callback Observer separation; `tool/diagnosticsreplay/source_adapter_lifecycle_test.go`
covers reference-only drift fixtures; `scripts/check-source-adapter-lifecycle-contract.sh/.ps1`
provide equivalent contract gates. See [guide](guides/source-adapter-lifecycle.md)
and [offline example](../examples/source-adapter-lifecycle/README.md).

`establish-application-outbox-mailbox-recovery-contract` is archived as 166. The following index maps each contract area to executable evidence; the bridge retains distinct dispatch accepted, target lifecycle, host effect evidence and outbox confirmation facts, and no ack, terminal, digest or replay result stands in for a business commit.

| Requirement | Implementation evidence |
| --- | --- |
| bounded opt-in descriptor, canonical digest and current host admission | `orchestration/outboxbridge/bridge.go`, `orchestration/outboxbridge/bridge_test.go` |
| mailbox native-owner delegation and binding persistence | `orchestration/mailbox/dispatch_binding_test.go`, `orchestration/outboxbridge/bridge_test.go` |
| scheduler native-owner delegation and binding persistence | `orchestration/scheduler/dispatch_binding.go`, `orchestration/scheduler/dispatch_binding_test.go`, `orchestration/outboxbridge/bridge_test.go` |
| crash-window recovery and business-commit separation | `integration/application_outbox_run_stream_contract_test.go`, `orchestration/outboxbridge/bridge_test.go` |
| reference-only replay and drift classification | `tool/diagnosticsreplay/application_outbox.go`, `tool/diagnosticsreplay/application_outbox_test.go`, `tool/diagnosticsreplay/testdata/application_outbox_dispatch.v1.json` |
| offline example and documented markers | `examples/application-outbox-recovery/main.go`, `examples/application-outbox-recovery/README.md` |
| equivalent contract gates and quality-path wiring | `scripts/check-application-outbox-mailbox-recovery-contract.ps1`, `scripts/check-application-outbox-mailbox-recovery-contract.sh`, `openspec/changes/archive/166-establish-application-outbox-mailbox-recovery-contract/verification.md` |
## Child continuation

`orchestration/composer/continuation_test.go` and
`continuation_runtime_test.go` cover bounded material, FileStore reopen,
atomic duplicate/conflict claims, existing scheduler identity and no-spawn
resume. `tool/diagnosticsreplay/child_continuation_test.go` covers reference-
only drift and unsupported form replay. Planbridge child-owner delegation is
covered by `orchestration/planbridge/native_binding_test.go`. The child source
position binding and fresh-owner pause/cursor evidence are covered by
`TestComposerRestoresChildContinuationWithFreshOwnersForEachPauseReason`,
`TestComposerResumeChildContinuationRejectsExpiredSourcePositionBeforeClaim`,
and `TestComposerResumeChildContinuationRejectsSourceGapBeforeClaim` in
`orchestration/composer/continuation_runtime_test.go`. The native continuation
gate runs these with the affected owner packages; child capability promotion
remains unsupported until its complete per-reason owner evidence is available.

## Plugin bundle contract

Owner: `extension`; contract: `plugin-bundle-contract`.
`extension/plugin` validates bounded bundle manifests, derives deterministic `plugin:<bundle>:<tool>` names and `<bundle>-<item>` descriptor identities, and applies `plugin.lock.v1` with stable ordering, atomic replacement and digest fail-closed checks. `extension/plugin/hookproc` runs argv-only hook processes with single-line JSON and bounded timeout/output, reusing the existing `extension` failure taxonomy. Admission stays owned by `extension.Admit`; a lock entry is installation state, never admission or business commit.

Evidence: `extension/plugin/bundle_test.go` (manifest bounds, duplicate/collapsed identities, namespacing), `extension/plugin/lock_test.go` (deterministic ordering, atomic save, digest mismatch, invalid document leaves the file untouched), `extension/plugin/hookproc/runner_test.go` (allow/deny/modify, invalid JSON, non-zero exit, output overflow, timeout, unknown decision). Offline example: `go run ./examples/plugin-bundle` (`plugin.marketplace=none`, `plugin.dynamic_loading=none`). Focused test: `go test ./extension/plugin/... -count=1`.

## Attention diagnostics projection

Owner: `runtime/diagnostics`; contract: `attention-diagnostics-projection`.
Unit bounds/classification/snapshot tests: `runtime/diagnostics/attention_test.go`;
recorder integration: `integration/attention_diagnostics_test.go`;
pure replay/drift: `tool/diagnosticsreplay/attention_test.go`;
dedicated gate: `scripts/check-attention-diagnostics-contract.ps1/.sh`;
example: `examples/attention-diagnostics`;
public semantics: [guide](guides/attention-diagnostics.md).
# Team continuation aggregation policy and fresh-process evidence is owned by
# `orchestration/teams` and covered by the team continuation contract gate.
