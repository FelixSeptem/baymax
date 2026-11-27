## Why

当前仓库已有 source adapter、`wakeuprouting` 只读 planner、`AdmitHostRun` dormant execution、scheduler claim 与 mailbox worker，但没有消费 `AdmissionIntent` 的驱动循环，也没有周期/定时触发原语。宿主若要实现主动式 personal agent，必须自建「事件 → 计划 → 受理 → 执行」的闭环，容易重复实现幂等、预算和 fail-closed 组合，或越权引入全局 dispatcher。

本提案交付宿主侧的有界驱动：单 session、单 worker、可注入 ledger 与预算，只委托既有 admission/execution owner，不新建队列、调度或终态。

## What Changes

- 新增 `orchestration/proactivedriver`：`Driver.Step/Run` 消费 `Triggers`、调用 `Planner.Plan`、经 `Admission.Admit` 与 `Executor.Execute` 完成一次闭环。
- 幂等：每个 `IdempotencyKey` 只发起一次 admission 尝试；`Ledger` 为窄接口，内置 `MemoryLedger` 仅进程内有效，已 `failed`/`succeeded` 的键不重试。
- 预算：`Config.MaxRunsPerWindow` 为进程内窗口预算；耗尽时返回 `ErrBudgetExhausted` 且不消费 trigger。
- fail-closed：planner 错误不认领 ledger、不调用 admission；rejected 不执行；未知 admission outcome 返回 typed error；空/越界幂等键在 admission 前拒绝。
- 新增 `examples/proactive-driver` 离线示例：真实 registry 亲和 + 两个事件（bound/unbound），输出 `driver.side_effects dispatcher=none`。
- 更新模块边界、contract index、roadmap 与 README。

## Capabilities

### New Capabilities

- `bounded-proactive-trigger-loop`: 定义宿主侧单 worker 主动驱动的闭环契约、幂等/预算/fail-closed 边界与委托规则。

### Modified Capabilities

- 无。`wakeuprouting`、`AdmitHostPlan`、runtime input admission、`core/runner` 执行入口与 ledger 外部实现均保持原语义；本提案只组合既有入口。

## Impact

- 代码：`orchestration/proactivedriver`（新增）。
- 测试：`orchestration/proactivedriver/driver_test.go`。
- 示例：`examples/proactive-driver`（新增）。
- 配置/诊断：无新增运行时配置键、QueryRuns 字段或诊断 writer。
- 兼容性：纯新增包；未接入的宿主行为不变。
- 风险：宿主把 driver 当成全局调度器。缓解：包文档、示例与 gate 固定单 worker、无队列、无 dispatcher。
- 回滚：删除新增包与示例即可；无持久化格式或配置变更。

## Example Impact Assessment

新增示例

`examples/proactive-driver` 演示事件 → wakeup plan → admission → execution 的有界闭环，并输出无 dispatcher/queue 的副作用声明。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-module-boundaries.md`, `examples/proactive-driver/README.md`
- 维护 owner：orchestration maintainers
- 验证证据：`go test ./orchestration/proactivedriver/... -count=1`, `go run ./examples/proactive-driver`, `bash scripts/check-docs-consistency.sh`, `openspec validate bounded-proactive-trigger-loop --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 新增 proactivedriver 有界组合边界 |
| components | 无需文档变更（附理由） | — | orchestration maintainers | 理由：新增包只组合既有 owner，无持久化组件 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键或运行时默认值 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 驱动契约与测试索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段或 writer |
| examples | 修改文档 | `examples/proactive-driver/README.md` | orchestration maintainers | 新增离线闭环示例 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 示例入口与契约测试 |
| best practices | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 单 worker、无 dispatcher、ledger 可注入 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | Q 状态与范围 |