## Why

路线图 W 候选要求核查：semantic compaction 切割上下文时，React Plan Notebook 与推理状态是否作为一等公民保留。核查结论是：

- 压缩只重写 `ModelReq.Messages` 的 `Content`，`Input` 与 `ToolResult` 只参与 token 估算、不被改写。
- React Plan Notebook 是 `core/runner` 的进程内控制对象（hook/diagnostics 使用），从不写入 `ModelReq.Messages`，因此压缩既不会丢弃它，也不会把它带入模型可见面。
- 推理摘要目前只有事件常量与流式事件语义，没有 adapter/runner 把它投影回 `types.Message`；`types.Message` 只有 `Role`/`Content`，因此压缩不接触推理状态。

也就是说，不存在“压缩丢弃 plan notebook / reasoning”的代码路径，但宿主如果按“压缩会保留推理与计划”的直觉使用，会得到错误预期。本提案把这一边界固化为证据文档与契约测试，不改变任何运行时行为。

## What Changes

- 新增 `docs/compaction-retained-reasoning-audit.md`：记录压缩输入范围、plan notebook owner、推理事件姿态、system/protected 保留规则、`Input`/`ToolResult` 不压缩边界与重开条件。
- 新增 `context/assembler/compaction_retention_audit_test.go`：固定“压缩只重写 message content、system/protected 原样保留、`Input`/`ToolResult` 不被改写”的契约。
- 更新 `docs/components/context.md`：补充压缩保留边界与不可推断项。
- 更新 `docs/mainline-contract-test-index.md`：登记新增契约测试。
- 更新 `docs/development-roadmap.md` 与 `README.md`：同步 W 项状态。

本提案**不修改任何 Go 生产代码、配置键、诊断字段或公开 API**。

## Capabilities

### New Capabilities

- `compaction-retention-evidence`: 固定上下文压缩对 plan notebook、推理状态、system/protected 消息与 `Input`/`ToolResult` 的实际保留边界，并给出重开条件。

### Modified Capabilities

- 无。`context/assembler` 的 truncate/semantic 压缩行为、`core/runner` 的 plan notebook 生命周期、推理事件 schema 均保持原语义；本提案只新增证据与断言。

## Impact

- 代码：无生产代码变更；新增一个测试文件。
- 测试：`context/assembler/compaction_retention_audit_test.go`（正向保留、负向“不得改写非 message 字段”、边界“system/protected 原样”）。
- 示例：无新增/修改示例。
- 配置/诊断：无新增配置键、QueryRuns 字段或诊断 writer。
- 兼容性：纯新增测试与文档；未接入宿主的路径行为不变。
- 风险：读者把“plan notebook 不在压缩输入中”误读为“plan notebook 是模型可见状态”，或把“推理不参与压缩”误读为“推理会被保留”。缓解：证据文档分别声明两侧边界与 unsupported 结论。
- 回滚：删除新增文档与测试并回退 roadmap/README 状态即可；无持久化格式或默认值变化。

## Example Impact Assessment

无需示例变更（附理由）：本提案只核查并固定既有行为，不新增运行时能力或配置；现有 `examples/agent-modes/react-plan-notebook-loop` 已演示 plan notebook 的 hook/diagnostics 同步语义，新增“压缩保留推理”示例会与 unsupported 边界冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：否
- 理由：不改变压缩算法、保留集合、配置默认值、诊断 schema 或公开 API；仅新增证据文档与断言既有行为的契约测试。文档明确“压缩不拥有 plan notebook 与推理状态”这一既有事实，而不是引入新语义。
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
