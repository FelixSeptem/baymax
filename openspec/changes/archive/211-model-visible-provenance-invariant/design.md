## Context

`hostprojection.Admit` 已强制 descriptor digest、reference 唯一性、capability/binding 等。`resolveAdmitted` 只校验材料 UTF-8、角色和字节上界，再将材料交给 assembler 注入消息；没有逐条 provenance 记录，也没有把 resolver 返回值与 admitted reference 对齐。

## Decision

新增“provenance-capable resolver”路径，而不是修改 `Resolver` 签名：

- `ProvenanceResolver` 在 `Resolver` 之上增加 `Provenance(reference, material) (EntryProvenance, error)`。
- `ResolveWithProvenance` / `ResolveBoundWithProvenance` 在返回材料前逐条校验。
- assembler 用类型断言选择路径：实现即强制，不实现保持旧语义。

理由：`Resolver` 是已归档公开契约，直接加方法会破坏所有宿主实现；接口扩展 + 显式新函数是 additive 且可回滚。

## Invariant

对每个 admitted `SourceReference`：

1. 必须恰好返回一条 `EntryProvenance`（解析失败 → `provenance_missing`）。
2. `Reference` 与 `Digest` 必须与 descriptor 中的值逐字节一致（否则 `provenance_mismatch`，字段 `provenance.identity`）。
3. `Length` 必须等于 `len(trim(Role)) + len(Content)`（否则 `provenance_mismatch`，字段 `provenance.length`）。
4. 记录结构上不得超过 reference/digest 字节上界（否则 `provenance_malformed`）。
5. 任一失败都不返回部分 materials 或 records。

记录不含 source body；digest 是 admitted identity，不是授权或 effect 证据。

## Assembler integration

`resolveHostProjectionStrict` 统一两个入口：

- `Assemble` 的 `resolveHostProjection`。
- `RestoreHandoffWithHostProjection` 的 correlated resolve。

resolver 实现 `ProvenanceResolver` → 走严格路径；否则走既有 `Resolve`。错误保持 `*hostprojection.Error`，由既有 `hostProjectionFailure` 分类。

## Failure matrix

| 条件 | Code |
| --- | --- |
| `Provenance` 返回 error / 缺字段 | `host_context.provenance_missing` |
| reference/digest 超界 | `host_context.provenance_malformed` |
| reference/digest 与 descriptor 不一致 | `host_context.provenance_mismatch` |
| length 与解析字节数不一致 | `host_context.provenance_mismatch` |

## Non-Goals

- 不保留原文，不新增全量重建 profile。
- 不新增配置键、QueryRuns 字段或诊断 writer。
- 不改变 admission、binding、handoff、压缩或终态语义。
- 不强制既有 resolver 迁移；未实现接口的宿主继续走约定式路径。

## Test Plan

- hostprojection：成功记录、缺失、identity 漂移、length 漂移、结构非法、`ResolveBoundWithProvenance` 先验 binding。
- assembler：provenance resolver 成功注入；length 漂移时在注入前失败且无部分消息。
- 既有 hostprojection/assembler 测试保持通过（旧 resolver 路径不变）。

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

## Risks / Mitigations

- 风险：把记录当授权。缓解：文档与测试固定“identity evidence only”。
- 风险：宿主误以为必须实现新接口。缓解：文档明确 opt-in by interface，旧路径不变。
- 风险：provenance 校验引入额外解析失败面。缓解：失败分类有限且稳定，不泄露 resolver 错误文本。
- 风险：后续想扩展 length/digest 语义。缓解：先更新 spec 与测试，再改实现。
