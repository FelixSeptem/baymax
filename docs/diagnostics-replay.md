# Diagnostics JSON Replay（精简 + readiness-timeout-health + arbitration 组合模式）

更新时间：2026-03-26

## 适用场景

- 复盘单次 run 的 Action Timeline 最小执行路径。
- 离线排障（无需连接运行时 API）。
- 回归校验（固定输入/输出契约）。

Durable task/attempt workspace binding 与 completion safe-point replay 属于离线、只读的 reference projection。Replay 不调用 provider、tool、Git、shell、workspace filesystem、mailbox transport 或 Runner；它只验证 bounded identifiers、hash/classification、correlation、idempotency 与 Run/Stream parity。

## 输入契约

### 3) Context Handoff 回放模式

上下文压缩运行交接使用版本化 `context_handoff.v1` fixture。fixture 至少包含 `handoff`、`run`、`stream` 三部分；回放校验 handoff schema、引用边界以及 Run/Stream 观察结果一致性。稳定漂移分类包括：

- `handoff_fact_loss`
- `handoff_reference_loss`
- `handoff_cut_invalid`
- `handoff_quality_below_threshold`
- `handoff_schema_drift`
- `handoff_restore_non_idempotent`
- `handoff_run_stream_mismatch`

示例 Go 调用：

```go
out, err := diagnosticsreplay.EvaluateHandoffFixtureJSON(raw)
```

回放是只读的；handoff 不复制 Session History、Checkpoint 或 Artifact 内容，只验证其引用投影。

### 1) 精简模式（D1）

当前仅支持 JSON 输入，支持两种形态：

1. `timeline_events` 数组（已归一化）
2. `events` 数组（原始事件，自动提取 `type=action.timeline`）

最小必填字段：
- `run_id`
- `sequence`（`> 0`）
- `phase`
- `status`
- `timestamp`（或 `time`，RFC3339）

### 2) Readiness-Timeout-Health 组合模式

组合模式用于跨域语义回放门禁（quality-gate blocking check），输入为版本化 fixture：

- `version`：当前固定 `a47.v1`
- `cases[]`：场景矩阵项，必须覆盖最小轴：
  - readiness：`ready|degraded|blocked` + `readiness_strict=true|false`
  - timeout：`profile|domain|request` + `none|clamped|rejected`
  - adapter health：`healthy|degraded|unavailable` + `closed|open|half_open` + `adapter_required=true|false`
- 每个 case 包含：`run`、`stream`、`expected`、`idempotency`
  - `run/stream/expected` 强约束字段：`status/primary_code/reason_taxonomy/timeout source + budget outcome + trace/circuit_state`
  - `idempotency`：`first_logical_ingest_total` 与 `replay_logical_ingest_total` 必须保持稳定

### 3) Cross-Domain Arbitration 组合模式

跨域 arbitration 模式用于验证 timeout/readiness/adapter-health 竞争下的固定裁决与 explainability 语义。

- `version`：支持 `a48.v1`（primary only）与 `a49.v1`（primary + explainability）
- `cases[]`：每个 case 必须包含 `run`、`stream`、`expected`、`idempotency`
- primary arbitration 强约束字段：
  - `runtime_primary_domain`
  - `runtime_primary_code`
  - `runtime_primary_source`
  - `runtime_primary_conflict_total`
- explainability 扩展强约束字段：
  - `runtime_secondary_reason_codes`（有界，最多 3 条，顺序稳定）
  - `runtime_secondary_reason_count`（保留截断前规模）
  - `runtime_arbitration_rule_version`
  - `runtime_remediation_hint_code`
  - `runtime_remediation_hint_domain`
- `idempotency`：`first_logical_ingest_total == replay_logical_ingest_total`

## 使用方式

### 精简模式 CLI

```bash
go run ./cmd/diagnostics-replay -input diagnostics.json
```

输出为精简 JSON：
- `run_id`
- `sequence`
- `phase`
- `status`
- `reason`（可选）
- `timestamp`

### 组合模式（Go API）

```go
raw, _ := os.ReadFile("integration/testdata/diagnostics-replay/a47/v1/composite-success.json")
out, err := diagnosticsreplay.EvaluateCompositeFixtureJSON(raw)
if err != nil {
    // err.(*diagnosticsreplay.ValidationError).Code
}
_ = out // deterministic normalized output
```

```go
raw, _ := os.ReadFile("integration/testdata/diagnostics-replay/a49/v1/success.json")
out, err := diagnosticsreplay.EvaluateArbitrationFixtureJSON(raw)
if err != nil {
    // err.(*diagnosticsreplay.ValidationError).Code
}
_ = out // deterministic normalized output
```

## 稳定错误码

- `invalid_json`
- `invalid_json_shape`
- `missing_timeline_events`
- `missing_required_field`
- `invalid_field_type`
- `invalid_timestamp`
- `schema_mismatch`（fixture 结构/版本/矩阵覆盖缺失）
- `semantic_drift`（taxonomy/source/state/idempotency 漂移）
- `ordering_drift`（ordering 非确定性漂移）
- `precedence_drift`（primary arbitration：timeout/reject 与 blocked/required/degraded 层级漂移）
- `tie_break_drift`（primary arbitration：同层 lexical tie-break 或 conflict_total 漂移）
- `taxonomy_drift`（primary arbitration：primary code/source/domain taxonomy 漂移）
- `secondary_order_drift`（explainability extension：secondary reason 排序/去重语义漂移）
- `secondary_count_drift`（explainability extension：secondary reason 规模语义漂移）
- `hint_taxonomy_drift`（explainability extension：remediation hint taxonomy 漂移）
- `rule_version_drift`（explainability extension：arbitration rule version 漂移）
- `durable_attempt_workspace_schema_drift`
- `durable_attempt_workspace_binding_drift`
- `durable_attempt_workspace_association_drift`
- `durable_attempt_workspace_integrity_drift`
- `durable_attempt_workspace_stale_attempt_drift`
- `completion_safe_point_schema_drift`
- `completion_safe_point_correlation_drift`
- `completion_safe_point_run_stream_parity_drift`
- `completion_safe_point_privacy_drift`

这些错误码用于 CI 契约回归和脚本自动判定，除非显式版本化，不应随意变更。

## durable 绑定与 completion fixture

`durable_attempt_workspace_binding.v1` 覆盖 absent/valid reference、lease rollover、显式 retry reuse 或 rebind、stale commit、missing/dirty/conflict/drift/checkpoint mismatch，以及 recovery reconciliation。`completion_safe_point_ownership.v1` 覆盖 mailbox correlation，accepted/duplicate/late/disconnected/not-applied/recovered 结果，terminal conflict，以及等价的 Run/Stream safe-point 观察结果。两个 schema 都会拒绝未知版本、格式错误或超大输入，以及原始 workspace 内容、completion body、reasoning、credential 或无界 payload。

既有 replay fixture 保持字节兼容。新增字段为 additive 且 nullable；consumer 可以忽略未知字段，并把缺失的 reference 视为 absent。回滚会移除这些 fixture namespace 与 gate 调用，不改变既有 D1、Agent Runtime Protocol、Realtime 或 snapshot replay 行为。

## 插件包契约 fixture

`extension/plugin` 的 bundle/lock 与 `extension/plugin/hookproc` 的子进程协议由单元测试覆盖，不引入持久化事件 fixture：清单校验、命名空间映射、锁文件排序/原子写入与 digest 校验都是纯函数或本地文件操作，子进程用例通过测试辅助进程构造。该 fixture 只作为只读契约证据，不是诊断事件源，也不参与 replay 恢复、重试或 business effect 提交。插件包 hook 的 `phase` 挂点是声明式字段：校验通过不产生事件、不启动子进程，hook 执行仍由宿主接线并经既有 extension hooks 诊断路径记录。宿主投影的 provenance 记录同样不是诊断事件：它只含 reference/digest/length，不进入 replay、handoff 或 QueryRuns，也不保留解析后的原文。聚焦命令：`go test ./extension/plugin/... -count=1`。

## CI 门禁

- Linux: `bash scripts/check-diagnostics-replay-contract.sh`
- PowerShell: `pwsh -File scripts/check-diagnostics-replay-contract.ps1`
- readiness-timeout-health 组合回放（blocking）：
  - Linux/PowerShell 统一由 `scripts/check-quality-gate.sh` / `scripts/check-quality-gate.ps1` 执行
  - 目标套件：`go test ./tool/diagnosticsreplay ./integration -run 'Test(ReplayContractCompositeFixture|ReplayContractPrimaryReasonArbitrationFixture|ReadinessTimeoutHealthReplayContract|PrimaryReasonArbitrationReplayContract)' -count=1`

建议在分支保护中将 `diagnostics-replay-gate` 设置为 required status check。

Durable binding/completion 使用独立阻断门禁：`bash scripts/check-durable-attempt-completion-replay-contract.sh` 或 `pwsh -File scripts/check-durable-attempt-completion-replay-contract.ps1`。
