## Why

`tool_schema_projection_readiness.v1` 已证明工具 schema 压力与选择质量可以离线评估，但明确声明“不启用运行时投影”。当宿主接入大量 MCP 工具时，把全部 schema 一次性提供给模型既昂贵又扩大提示注入面；被策略禁止的工具也不应出现在模型可见工具面中。

本提案提供运行时之前的最小公共契约：一个有界、确定性的工具面投影规划器。宿主用它生成“完整 schema 子集 + 仅名称/摘要的延迟子集 + 被拒绝工具列表”，再构造自己的模型请求。它不改变 runner 的终态语义，也不在库内直接调用模型。

## What Changes

- 新增 `tool/surfaceprojection` 包，拥有 `tool_surface_projection.v1` 契约。
- 输入为已准入（`admitted=true`）工具快照，只接受 schema digest 与字节数，不接受原始 schema 正文。
- 投影先应用 `DenyTools` / `AllowTools`，再按 `DeferSchemas` 与 `MaxFullSchemas` 决定完整或延迟披露。
- 输出为确定性排序的 `Full` / `Deferred` / `Denied`，并记录 `SavedSchemaBytes` 与稳定 reason codes。
- 新增离线示例 `examples/tool-surface-projection`。
- 不新增运行时配置键，不修改 `core/runner`、`core/types`、Provider SDK 或诊断 writer。

## Capabilities

### New Capabilities

- `tool-surface-projection`: 有界、确定性的工具面投影契约，支持 deny/allow 预过滤与 schema 渐进披露。

### Modified Capabilities

- 无。

## Impact

- 代码：新增 `tool/surfaceprojection`（纯函数、无网络/文件系统/时钟/模型依赖）；新增示例。
- 测试：版本、边界、准入、重复、deny/allow、延迟披露、确定性、digest 稳定性、无原始 schema。
- 配置：无运行时配置键；策略由宿主在调用时提供。
- 诊断：不写 `RuntimeRecorder`；reason/error code 属于本包返回值契约。
- 兼容性：新增包，不改变既有 API 或行为。
- 风险：宿主可能把延迟条目误当作可调用完整 schema；缓解：`SchemaPresent=false` 与 `Disclosure=deferred` 显式区分，README 说明。
- 回滚：删除新包与示例即可；无持久化迁移。

## Example Impact Assessment

新增示例

离线示例位于 `examples/tool-surface-projection`，演示 deny 过滤、schema 延迟披露与确定性结果。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`tool/surfaceprojection/README.md`, `docs/components/tools.md`, `docs/mainline-contract-test-index.md`, `examples/tool-surface-projection/README.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：tool maintainers
- 验证证据：`go test ./tool/surfaceprojection/... -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | tool maintainers | 理由：新包无反向依赖，不改变模块边界 |
| components | 修改文档 | `docs/components/tools.md` | tool maintainers | 工具面投影职责与边界 |
| configuration | 修改文档 | `tool/surfaceprojection/README.md` | tool maintainers | 宿主侧 Policy 字段与默认值 |
| contract/API | 新增文档 | `tool/surfaceprojection/README.md` | tool maintainers | `tool_surface_projection.v1` 输入输出与 reason codes |
| diagnostics | 修改文档 | `tool/surfaceprojection/README.md` | tool maintainers | 错误码与 reason codes 不属于 RuntimeRecorder |
| examples | 新增文档 | `examples/tool-surface-projection/README.md` | tool maintainers | 离线示例运行方式与边界 |
| CLI/integration | 修改文档 | `docs/components/tools.md` | integration owner | 宿主接入顺序：准入→投影→模型请求 |
| best practices | 修改文档 | `docs/components/tools.md` | tool maintainers | deny 先行、延迟条目不可直接执行 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |
