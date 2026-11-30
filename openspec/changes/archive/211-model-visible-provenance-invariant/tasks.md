## Implementation Tasks

- [x] `hostprojection` 新增 `EntryProvenance`、`ProvenanceResolver`、三个稳定分类码。
- [x] 实现 `ResolveWithProvenance` / `ResolveBoundWithProvenance`，失败时不返回部分 materials/records。
- [x] assembler 的 `resolveHostProjection` 与 correlated restore 在 resolver 实现新接口时强制 provenance。
- [x] 新增 `context/hostprojection/provenance_test.go`（成功、缺失、identity/length 漂移、结构非法、binding 前置）。
- [x] 新增 assembler 用例：成功注入与漂移拒绝且无部分消息。
- [x] `docs/guides/integration.md`、`docs/components/context.md`、`docs/runtime-config-diagnostics.md`、`docs/diagnostics-replay.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md`、`README.md` 同步。
- [x] `go test ./context/hostprojection/... ./context/assembler/... -count=1`
- [x] `openspec validate model-visible-provenance-invariant --strict`
- [x] `pwsh -NoProfile -File scripts/check-openspec-example-impact-declaration.ps1`
- [x] `pwsh -NoProfile -File scripts/check-openspec-documentation-impact.ps1`
- [x] `pwsh -NoProfile -File scripts/check-semantic-labeling-governance.ps1`
- [x] `pwsh -NoProfile -File scripts/check-docs-consistency.ps1`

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
