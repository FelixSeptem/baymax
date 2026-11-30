## Implementation Tasks

### Audit evidence

- [x] 新增 `docs/compaction-retained-reasoning-audit.md`：记录压缩输入/输出范围、plan notebook owner、推理事件姿态、system/protected 保留与 `Input`/`ToolResult` 不压缩边界。
- [x] 在文档中给出结论表与重开条件：plan notebook 不属于模型可见面；推理保留不由压缩承诺，扩展需走同域阈值治理与诊断。

### Contract tests

- [x] 新增 `context/assembler/compaction_retention_audit_test.go`。
- [x] `TestCompactionRetainsSystemAndProtectedMessages`：truncate 路径保留 system/protected 与 `Input`/`ToolResult`。
- [x] `TestSemanticCompactionSkipsSystemAndProtectedMessages`：semantic 路径不把 system/protected 送入摘要且逐字节保留。

### Documentation

- [x] 更新 `docs/components/context.md` 的压缩保留边界。
- [x] 更新 `docs/mainline-contract-test-index.md` 登记新增测试与聚焦命令。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md` 的 W 项状态。

### Gate evidence

- [x] `go test ./context/assembler/... -count=1` → 通过（含新增两个用例）。
- [x] `openspec validate compaction-retained-reasoning-audit --strict` → valid。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`、`check-openspec-documentation-impact.ps1`、`check-semantic-labeling-governance.ps1`、`check-docs-consistency.ps1` 的 roadmap 一致性子门禁 → 通过。
- [x] `go test ./... -count=1` → 除 Windows 沙箱下 `TestPublicSemanticDocumentationCommitmentGateFixtures` 的 TempDir 清理访问拒绝外全部通过；该 suite 在非沙箱重跑通过（218.8s）。
- [x] `go test ./tool/contributioncheck -run "TestReleaseStatusParityDocsConsistency|TestDocumentationNavigation" -count=1` → 通过。
- [x] `pwsh -File scripts/check-quality-gate.ps1` → 无法端到端完成：本机 `pwsh` profile 将 `GOROOT` 强制为旧安装 `D:\go`（go1.26.8），而 `go` 可执行文件为 go1.26.10，子步骤 `check-application-outbox-mailbox-recovery-contract` 报 `compile: version "go1.26.8" does not match go tool version "go1.26.10"`。该子门禁用 `pwsh -NoProfile` 单独运行通过；`go test ./... -count=1` 在本环境直接运行通过。影响项仅为本机环境，与本提案改动无关。

## Example Impact Assessment

无需示例变更（附理由）：本提案只核查并固定既有行为，不新增运行时能力或配置；现有 `examples/agent-modes/react-plan-notebook-loop` 已演示 plan notebook 的 hook/diagnostics 同步语义，新增“压缩保留推理”示例会与 unsupported 边界冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：否
- 理由：不改变压缩算法、保留集合、配置默认值、诊断 schema 或公开 API；仅新增证据文档与断言既有行为的契约测试。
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
