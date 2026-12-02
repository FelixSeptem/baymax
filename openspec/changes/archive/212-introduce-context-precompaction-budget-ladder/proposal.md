## Why

上下文压缩目前主要由压力档位触发，直接进入 truncate/semantic compaction；缺少“更便宜、更早、可逆”的前置层。单条工具输出可以在不使用摘要模型的情况下挤占大量窗口，而宿主无法在不改变现有压缩策略的前提下限制它。Claude Code 的五层压缩管线（单条工具结果预算 → snip → microcompact → 读时投影 → 全量摘要）表明，前置层可以在不引入新终态语义的情况下显著降低压缩成本。

本提案补齐其中两层：**单条工具结果预算**与**读时投影**。两者都只作用于本次模型请求的 `Messages`，不写回 journal，不建立第二本账本，默认关闭。

## What Changes

- 新增 opt-in 配置 `context_assembler.pre_compaction.enabled` 及三个有界参数：`tool_result_max_runes`、`tool_result_head_runes`、`keep_recent_tool_results`。
- 在压力压缩之前新增前置整形：超限 `role=tool` 消息替换为含 digest/length 的 reference-only 占位；只保留最近 N 条工具结果，更早的替换为 elided 占位。
- system 与 protected 消息原样保留；输入 `Messages` 不被原地修改，输出为新的切片；重复执行结果稳定。
- 在 `AssembleStage` 增加 additive、nullable、default 的诊断计数：`pre_compaction_enabled`、`pre_compaction_tool_result_budgeted`、`pre_compaction_read_time_projected`、`pre_compaction_saved_runes`。
- 不改变 truncate/semantic compaction、spill/swap-back、预算投影、终态语义或 Run/Stream 对等性。

## Capabilities

### New Capabilities

- `context-precompaction-budget-ladder`: 在既有压力压缩前提供可关闭的单条工具结果预算与读时投影，二者只重写本次模型请求的消息正文。

### Modified Capabilities

- `context`: 压缩流水线增加前置整形阶段；既有压缩、spill、handoff、budget projection 语义不变。

## Impact

- 代码：`runtime/config` 新增配置结构与校验；`context/assembler` 新增前置整形实现与接入点；`core/types` 新增 4 个诊断计数。
- 测试：`runtime/config` 默认值/校验/环境变量；`context/assembler` 正向替换、保护消息跳过、读时投影、幂等、输入不可变、默认关闭不变。
- 示例：无需新增示例；现有示例默认行为不变。
- 配置/诊断：新增 4 个配置键与 4 个 additive 诊断字段；无 QueryRuns schema 破坏。
- 兼容性：默认 `enabled=false`，未显式开启的宿主行为逐字节不变。
- 风险：reference-only 占位会丢失正文；缓解：文档声明正文不由 assembler 保留，宿主可用 digest 从自己的工具结果存储重建。
- 回滚：关闭配置即回到既有压缩路径；删除新增文件与字段不涉及持久化格式迁移。

## Example Impact Assessment

无需示例变更（附理由）：能力默认关闭且只影响显式开启的宿主；新增示例需要真实模型与工具链，会超出 offline contract 示例边界。集成说明已写入 `docs/guides/integration.md`。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `docs/components/context.md`, `docs/guides/integration.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：context maintainers
- 验证证据：`go test ./context/assembler/... ./runtime/config/... -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | context maintainers | 理由：未新增包或依赖方向，前置整形位于既有 context/assembler |
| components | 修改文档 | `docs/components/context.md` | context maintainers | 补充前置整形顺序、保护集合与诊断计数 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | context maintainers | 新增 4 个配置键、默认值与校验 |
| contract/API | 修改文档 | `docs/guides/integration.md` | context maintainers | 说明 opt-in 接入与 reference-only 边界 |
| diagnostics | 修改文档 | `docs/mainline-contract-test-index.md` | context maintainers | 登记新增诊断计数与契约测试 |
| examples | 修改文档 | `docs/guides/integration.md` | context maintainers | 说明默认关闭，现有示例不受影响 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | integration owner | 宿主开启方式与回滚开关 |
| best practices | 修改文档 | `docs/components/context.md` | context maintainers | 工具正文不由 assembler 保留，需用 digest 重建 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 登记本提案当前状态 |
