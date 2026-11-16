# 组件责任索引

组件页面统一回答目的、自有事实/状态、输入输出、依赖边界、生命周期、失败/回滚、可观测性、验证和事实源问题。它们是组件导航，不是平行的 API spec；字段约束和终态语义仍以代码、测试和 `openspec/specs` 为准。

建议先读[设计原则](../architecture/design-principles.md)、[运行生命周期](../architecture/runtime-lifecycle.md)和[模块 ownership](../architecture/module-ownership.md)，再进入具体组件。每页的“验证与事实源链接”给出最小验证入口；发生冲突时回到[文档事实源与迁移矩阵](../documentation-ownership.md)。

| 组件 | 页面 | 主要事实源 |
| --- | --- | --- |
| 运行器 | [runner.md](runner.md) | `core/runner`、runtime 测试 |
| 上下文 | [context.md](context.md) | `context/`、context 契约门禁 |
| 记忆 | [memory owner README](../../memory/README.md) | `memory/`、memory 契约门禁 |
| 提供方 | [providers.md](providers.md) | `model/<provider>` |
| 工具 | [tools.md](tools.md) | `tool/*` |
| 编排 | [orchestration.md](orchestration.md) | `orchestration/*`、`a2a/*` |
| 运行时 | [runtime.md](runtime.md) | `runtime/*` |
| 可观测性 | [observability.md](observability.md) | `observability/*`、诊断 |
| 适配器 | [adapters.md](adapters.md) | `adapter/*`、`integration/*` |
| 原生事件适配器 | [eventadapter owner README](../../host/eventadapter/README.md) | `host/eventadapter`、源事件契约 |
| 上下文交接/投影 | [交接](../../context/handoff/README.md), [宿主投影](../../context/hostprojection/README.md) | `context/handoff`、`context/hostprojection` |
| 集成验证 | [integration README](../../integration/README.md) | `integration/*`、contract/replay 套件 |
| MCP | [mcp.md](mcp.md) | `mcp/*` |
| 扩展 | [extensions.md](extensions.md) | 扩展包与门禁 |
| 技能 | [skills.md](skills.md) | `skill/*`、`.codex/skills` |

## 组件页阅读顺序

1. **目的**：确认组件解决的问题和明确非目标。
2. **自有事实/状态**：确认它是事实 owner、投影者还是只读查询者。
3. **输入/输出**：确认输入准入、输出、typed error 和边界。
4. **依赖与禁止依赖**：确认允许/禁止的依赖方向。
5. **生命周期 / 失败 / 回滚**：确认状态转移、重试、取消、恢复和回滚 owner。
6. **可观测性**：确认 RuntimeRecorder、事件投影和脱敏责任。
7. **验证与事实源链接**：确认测试、replay、gate 与事实源。
