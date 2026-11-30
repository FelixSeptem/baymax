## Context

路线图 W 候选（`compaction-retained-reasoning-audit`）要求在既有 context 压缩同域内核查「保留推理 + 压缩」是否成立，并明确“核查本身不改行为”。本设计只记录核查方法与结论，并把它转成可回归的契约断言。

## Audit Method

1. 沿压缩调用链确认输入与输出边界：
   - `Assembler.Assemble` → `applyPressureCompactionAndSwapback` → `applyCompaction` → `truncateCompactor` / `semanticCompactor`。
   - 两个 compactor 都只遍历 `req.ModelReq.Messages`；`ToolResult` 只参与 `estimateContextTokens` 与 token 计数。
2. 确认 system/protected 保留：
   - truncate：`strings.EqualFold(role,"system") || isProtectedMessage(...)` 直接 append 原消息。
   - semantic：同样的判断在语义摘要前短路，原样保留。
3. 确认 plan notebook 归属：`core/runner/react_plan_notebook.go` 定义 notebook；`runner.go` 只在 hook/diagnostics 路径使用；`toModelRequest` 只复制 `Input`/`Messages`/`ToolResult`，没有 notebook 注入点。
4. 确认推理状态：`types.Message` 只有 `Role`/`Content`；`ModelEventTypeResponseReasoningDelta` 只是事件常量，当前没有 adapter/runner 把推理摘要投影回消息。

## Findings

| 事实 | 结论 | 证据 |
| --- | --- | --- |
| 压缩重写范围 | 仅 `ModelReq.Messages[].Content` | `context/assembler/compactor.go` 两个 compactor 的循环 |
| system/protected 消息 | 原样保留，不截断、不摘要 | `compactor.go` truncate/semantic 分支 |
| `Input` / `ToolResult` | 计数但不改写 | `context_pressure_recovery.go` 的 token 估算与 compaction 输出 |
| React Plan Notebook | runner 进程内控制对象，不在消息中 | `core/runner/runner.go` notebook 创建/hook/diagnostics；`toModelRequest` |
| 推理摘要 | 事件流语义，无 message 投影 | `core/types/types.go` 的 `Message` 与 reasoning 事件常量 |

## Invariants to Pin

1. Truncate compaction 不得删除消息、不得改写 system/protected 消息、不得改写 `Input`/`ToolResult`。
2. Semantic compaction 不得把 system/protected 消息送入语义摘要；这些消息必须逐字节保留。
3. 压缩不得新增“plan 状态消息”或“推理消息”；plan notebook 与推理保留属于各自 owner，不由压缩推断。

## Non-Goals

- 不实现“推理保留”能力；若需要，必须在同一 context 压缩域内新增显式投影与阈值治理、诊断标注，并单独提案。
- 不改变 plan notebook 的 hook/diagnostics 语义。
- 不新增配置键、QueryRuns 字段或诊断 writer。

## Test Plan

- `TestCompactionRetainsSystemAndProtectedMessages`：warning zone + truncate，断言 system/protected 原样、长消息被 squash、`Input`/`ToolResult` 不变。
- `TestSemanticCompactionSkipsSystemAndProtectedMessages`：semantic 模式，断言模型客户端只收到可压缩消息、system/protected 原样保留、消息数量不变。
- 两个用例都断言 `result.Stage.PressureZone` 与 `CompactionMode`，确保确实经过压缩路径。

## Risks / Mitigations

- 风险：测试依赖 token 阈值与 zone 计算，易随默认值漂移。缓解：显式设置 `MaxContextTokens`、`PercentThresholds`、`AbsoluteThresholds` 与 `Squash.MaxContentRunes`。
- 风险：semantic 用例依赖模型客户端桩。缓解：使用现有 `modelClientFunc` 桩，断言调用次数与输入，而不是依赖真实 provider。

## Example Impact Assessment

无需示例变更（附理由）：本提案只核查并固定既有行为，不新增运行时能力或配置；现有 `examples/agent-modes/react-plan-notebook-loop` 已演示 plan notebook 的 hook/diagnostics 同步语义，新增“压缩保留推理”示例会与 unsupported 边界冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：否
- 文档同步状态：无需同步（附理由）：仅新增既有压缩行为的核查证据与契约断言，未改变运行时行为、API、配置、诊断或支持边界。
- 维护文档：`docs/compaction-retained-reasoning-audit.md`, `docs/components/context.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：context maintainers
- 验证证据：`go test ./context/assembler/... -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`, `openspec validate compaction-retained-reasoning-audit --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | context maintainers | 理由：无新增包、依赖方向或分层边界变化 |
| components | 修改文档 | `docs/components/context.md` | context maintainers | 补充压缩保留集合与 plan notebook/推理边界 |
| configuration | 无需文档变更（附理由） | — | context maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/compaction-retained-reasoning-audit.md` | context maintainers | 固定压缩输入范围与不可推断项 |
| diagnostics | 无需文档变更（附理由） | — | context maintainers | 理由：不新增诊断字段、事件或 writer |
| examples | 无需文档变更（附理由） | — | context maintainers | 理由：新增示例会暗示推理被保留，与 unsupported 声明冲突 |
| CLI/integration | 无需文档变更（附理由） | — | context maintainers | 理由：无 CLI、配置或 integration 入口变化 |
| best practices | 新增文档 | `docs/compaction-retained-reasoning-audit.md` | context maintainers | 宿主指引：plan notebook 走 hook/diagnostics，压缩不保证推理保留 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | W 项状态、核查结论与重开条件 |
