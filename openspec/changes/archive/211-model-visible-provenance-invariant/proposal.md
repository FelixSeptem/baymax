## Why

归档 192 已交付模型可见面 revision/digest/length 事实，但“凡进入模型请求的条目都有可校验 provenance 记录”仍是约定：`hostprojection.Resolve` 只要求 descriptor 每项有 opaque reference+digest，resolver 返回的材料没有与 admit 事实对齐的逐条记录，宿主少报 digest/length 也不会被运行时拒绝。

本提案把该约定升级为运行时不变量：宿主 resolver 声明支持 provenance 时，每个模型可见条目必须返回与 admitted descriptor 一致、且长度与解析结果一致的记录；缺失或漂移 fail-closed。默认仍不保留原文，记录不构成授权或业务提交。

## What Changes

- `context/hostprojection` 新增：
  - `EntryProvenance`（reference/digest/length，无原文）。
  - `ProvenanceResolver` 接口（在既有 `Resolver` 之上增加 `Provenance`）。
  - `ResolveWithProvenance` / `ResolveBoundWithProvenance`。
  - 稳定分类：`host_context.provenance_missing`、`host_context.provenance_malformed`、`host_context.provenance_mismatch`。
- `context/assembler`：`resolveHostProjection` 与 correlated restore 在 resolver 实现 `ProvenanceResolver` 时强制 provenance；缺失/漂移在注入前 fail-closed，不产生部分消息。
- 文档：`docs/guides/integration.md`、`docs/components/context.md`、`docs/runtime-config-diagnostics.md`、`docs/diagnostics-replay.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md`、`README.md`。

不新增配置键、QueryRuns 字段、诊断 writer 或原文保留；未实现 `ProvenanceResolver` 的宿主保持既有 `Resolve` 语义。

## Capabilities

### New Capabilities

- 无。

### Modified Capabilities

- `host-context-assembly-handoff`：新增“模型可见条目必须提供可校验 provenance”的要求与失败分类；既有 admission、capability、binding、handoff 语义不变。

## Impact

- 代码：`context/hostprojection/provenance.go`（新增）、`context/assembler/assembler.go`、`context/assembler/handoff.go`。
- 测试：`context/hostprojection/provenance_test.go`、`context/assembler/host_projection_test.go`。
- 示例：无新增/修改示例。
- 配置/诊断：无新增配置键或 QueryRuns 字段；不新增诊断事件。
- 兼容性：opt-in by interface；既有 resolver 不受影响。
- 风险：宿主把 provenance 记录当授权或原文留存。缓解：文档固定“只含 reference/digest/length、不构成授权”，测试固定失败分类与无部分注入。
- 回滚：移除新增接口/函数并恢复 assembler 直接调用 `Resolve` 即可；无持久化格式迁移。

## Example Impact Assessment

无需示例变更（附理由）：不变量由调用方 resolver 是否实现 `ProvenanceResolver` 启用，现有离线示例的 resolver 未实现该接口，行为不变；新增示例会暗示 provenance 是默认强制入口，与 opt-in 边界冲突。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/guides/integration.md`, `docs/components/context.md`, `docs/runtime-config-diagnostics.md`, `docs/diagnostics-replay.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：context maintainers
- 验证证据：`go test ./context/hostprojection/... ./context/assembler/... -count=1`, `openspec validate model-visible-provenance-invariant --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | context maintainers | 理由：无新增包或依赖方向，provenance 在既有 hostprojection 内 |
| components | 修改文档 | `docs/components/context.md` | context maintainers | 新增模型可见面 provenance 不变量段 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | context maintainers | 说明无新增配置键、由 resolver 接口启用 |
| contract/API | 修改文档 | `docs/guides/integration.md` | context maintainers | 新增接口、三个分类码与失败语义 |
| diagnostics | 修改文档 | `docs/diagnostics-replay.md` | context maintainers | provenance 记录不进入 replay/QueryRuns、不保留原文 |
| examples | 修改文档 | `README.md` | context maintainers | 示例清单注明该不变量为接口启用、未新增示例 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | context maintainers | assembler 与 correlated restore 的接入要求 |
| best practices | 修改文档 | `docs/components/context.md` | context maintainers | provenance 不构成授权或业务提交 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | X 项状态与范围 |
