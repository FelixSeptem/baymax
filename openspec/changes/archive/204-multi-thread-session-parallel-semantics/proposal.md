## Why

`orchestration/teams` 已支持 `serial`/`parallel`/`vote`，`orchestration/wakeuprouting` 也已引入可选的 thread 身份分量，但 session 内的 thread 语义从未定义：它可能是「因果 Run 链」，也可能是「会话内并行执行单元」，两种解释对输入、检查点、游标和终态的要求完全不同。当前 runtime 的输入 lane、checkpoint 索引、event cursor 和 terminal arbiter 都没有 thread 维度，宿主若按并行执行单元的直觉使用 thread，会得到静默串台、恢复材料错配或提前终止。

路线图把该项限定为「先做语义决策、不改代码」。本提案交付这一决策：冻结 thread 语义、列出反向决策所需的影响清单和负向用例，并明确 0.x 的 unsupported 边界，避免后续实现各自解释。

## What Changes

- 新增 `docs/multi-thread-session-parallel-semantics.md`：记录 thread = 因果 Run 链标识、session 单 active Run 契约、并行 thread 显式 unsupported，以及宿主指引。
- 以表格固化现状证据（active Run 注册、steering、follow-up、checkpoint、cursor、terminal arbiter、teams、thread routing），全部指向既有代码 owner。
- 给出若改为「thread = 并行执行单元」时必须完成的四处影响清单（runtime input、checkpoint key、event cursor、terminal arbiter）与连带面（并发准入、诊断、claim 身份、部署证据）。
- 给出重开决策的负向用例门槛：并行 thread 不得共享 pending slot、终态、session cursor 或 checkpoint 索引；不得用 teams 冒充 session thread。
- 同步 `README.md`、`docs/README.md`、`docs/development-roadmap.md` 的 P 项状态与入口。

本提案**不修改任何 Go 代码、配置键、诊断字段或公开 API**。

## Capabilities

### New Capabilities

- `multi-thread-session-parallel-semantics`: 冻结 session 内 thread 的语义归属、并行 thread 的 unsupported 边界，以及重开决策所需的影响清单与负向用例。

### Modified Capabilities

- 无。`core/runner` 输入/游标、`core/checkpoint`、`core/types` terminal arbiter、`orchestration/teams` 与 `orchestration/wakeuprouting` 的现有语义均不变；本提案只冻结解释边界。

## Impact

- 代码：无。
- 测试：无新增代码测试；语义文档以既有 owner 的测试与 spec 为证据来源。
- 示例：无新增/修改示例。
- 配置/诊断：无新增配置键、QueryRuns 字段或诊断 writer。
- 兼容性：不改变任何运行时行为；文档明确了既有行为的解释边界。
- 风险：读者把「已列出反向影响清单」误读为「并行 thread 已支持」。缓解：文档在决策与宿主指引中重复声明 unsupported，且负向用例作为重开门槛。
- 回滚：删除新增文档与状态更新即可；无代码、持久化或配置变更。

## Example Impact Assessment

无需示例变更（附理由）：本提案是纯语义决策，不新增运行时能力、配置或契约实现；现有 `examples/team-*` 与 session follow-up 示例已分别表达「orchestration 层并行」和「会话内顺序续写」。若新增「并行 thread」示例，会与 unsupported 声明冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/multi-thread-session-parallel-semantics.md`, `docs/README.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：runtime maintainers
- 验证证据：`bash scripts/check-docs-consistency.sh`, `bash scripts/check-openspec-documentation-impact.sh`, `bash scripts/check-openspec-example-impact-declaration.sh`, `openspec validate multi-thread-session-parallel-semantics --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 冻结 thread 语义与 session active Run 契约，附 8 项 owner 证据 |
| components | 无需文档变更（附理由） | — | runtime maintainers | 理由：无新增包、组件或依赖方向变化 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 明确未新增 API，只冻结 thread 的解释边界与 unsupported 声明 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段、事件或 writer |
| examples | 无需文档变更（附理由） | — | runtime maintainers | 理由：纯语义决策，新增并行 thread 示例会误导为已支持 |
| CLI/integration | 无需文档变更（附理由） | — | runtime maintainers | 理由：无 CLI、配置或 integration 入口变化 |
| best practices | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 宿主指引：并行用 teams 或独立 session，因果续写用 follow-up |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | P 项状态、范围与重开条件 |