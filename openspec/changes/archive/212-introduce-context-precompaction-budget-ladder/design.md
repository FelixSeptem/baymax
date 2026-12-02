## Context

`applyPressureCompactionAndSwapback` 在压力分区后直接调用 `applyCompaction`。`truncateCompactor` 与 `semanticCompactor` 都只重写 `ModelReq.Messages` 的 `Content`，并保留 system/protected。现有实现没有“单条工具结果预算”或“读时投影”，因此一条长工具输出只能等到整体压缩时才被处理，且可能触发语义摘要成本。

## Decision

在压力分区与 token 估算之前插入两个纯函数 shaper，顺序固定：

1. `applyToolResultBudget`：对超过 `tool_result_max_runes` 的 `role=tool` 消息，替换为
   `[tool_result_ref digest=<sha256-12> chars=<n>]` 加至多 `tool_result_head_runes` 的前缀。
2. `applyReadTimeProjection`：当工具结果数量超过 `keep_recent_tool_results` 时，把更早的替换为
   `[tool_result_elided digest=<sha256-12> chars=<n>]`。

两者都：
- 跳过 system 与 `isProtectedMessage` 命中的消息；
- 不原地修改输入切片，返回新切片；
- 对已是占位格式或未超限的消息保持字节不变；
- 只在 `context_assembler.pre_compaction.enabled=true` 时执行。

接入点位于 `swapBackIfNeeded` 之后、`countContextTokens` 之前，使预算与压力判断看到整形后的消息。

## Invariant

- system/protected 消息逐字节保留。
- 非 tool 消息不被前置整形改写。
- 输出长度不得大于输入长度；替换后若更长则放弃该条替换。
- 同一输入重复执行得到相同输出与相同诊断计数（digest 稳定）。
- 输入 `[]types.Message` 不被修改，调用方原切片保持不变。
- 前置整形不是压缩终态：不产生 terminal、不写 journal、不改变 handoff 边界。

## Failure matrix

| 条件 | 行为 |
| --- | --- |
| `enabled=false` | 直接返回原消息，计数为 0，行为与既有版本一致 |
| `tool_result_max_runes <= 0` | 配置校验失败，fail-fast |
| `tool_result_head_runes < 0` 或 `>= tool_result_max_runes` | 配置校验失败，fail-fast |
| `keep_recent_tool_results < 0` | 配置校验失败，fail-fast |
| 替换后不短于原文 | 跳过该条，不产生半截占位 |
| 工具结果受保护 | 跳过该条 |

## Non-Goals

- 不实现模型摘要式 microcompact、cache-aware 压缩或 snip 删除消息。
- 不持久化被替换正文，不新增 spill 记录类型。
- 不改变 spill/swap-back、budget projection、handoff、restore 或 Run/Stream 终态语义。
- 不新增 QueryRuns 字段或诊断 writer；计数只进入既有 `AssembleStage`。

## Test Plan

- `runtime/config`：默认值、环境变量覆盖、非法参数 fail-fast。
- `context/assembler`：
  - 默认关闭时消息与统计不变；
  - 超限工具结果被替换且 digest/length 正确；
  - system/protected 不被替换；
  - 只保留最近 N 条工具结果；
  - 输入切片不可变；
  - 重复调用幂等；
  - 非 tool 消息不受影响。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `docs/components/context.md`, `docs/guides/integration.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：context maintainers
- 验证证据：`go test ./context/assembler/... ./runtime/config/... -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | context maintainers | 理由：未新增包或依赖方向 |
| components | 修改文档 | `docs/components/context.md` | context maintainers | 前置整形顺序、保护集合与诊断计数 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | context maintainers | 4 个配置键、默认值与校验 |
| contract/API | 修改文档 | `docs/guides/integration.md` | context maintainers | opt-in 接入与 reference-only 边界 |
| diagnostics | 修改文档 | `docs/mainline-contract-test-index.md` | context maintainers | 诊断计数与契约测试登记 |
| examples | 修改文档 | `docs/guides/integration.md` | context maintainers | 默认关闭，现有示例不受影响 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | integration owner | 开启方式与回滚开关 |
| best practices | 修改文档 | `docs/components/context.md` | context maintainers | 正文不保留，使用 digest 重建 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |

## Risks / Mitigations

- 风险：宿主误以为占位保留了正文。缓解：文档明确 reference-only，正文由宿主工具结果存储负责。
- 风险：读时投影与既有 truncate 语义叠加。缓解：投影只替换 tool 消息，且默认关闭；测试覆盖两种组合。
- 风险：新增配置键破坏 fail-fast。缓解：默认值与校验在 `DefaultConfig` 与 `Validate` 同源，环境变量测试覆盖。
