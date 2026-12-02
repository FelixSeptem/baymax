## Implementation Tasks

### Configuration

- [x] 在 `runtime/config` 增加 `ContextAssemblerPreCompactionConfig` 与 `ContextAssembler.PreCompaction` 字段。
- [x] 增加默认值、Viper 绑定与 fail-fast 校验。
- [x] 增加默认值与非法参数测试（`runtime/config/precompaction_config_test.go`）。

### Context assembler

- [x] 新增 `context/assembler/precompaction.go`：工具结果预算与读时投影纯函数。
- [x] 在压力压缩前接入前置整形，并写入 `AssembleStage` 诊断计数。
- [x] 在 `core/types` 增加 4 个 additive 诊断字段。

### Contract tests

- [x] 默认关闭时消息与统计不变。
- [x] 超限工具结果替换为 digest/length 占位。
- [x] system/protected 消息原样保留。
- [x] 只保留最近 N 条工具结果。
- [x] 输入切片不可变且重复调用幂等。
- [x] 非 tool 消息不受影响。

### Documentation

- [x] 更新 `docs/runtime-config-diagnostics.md` 的配置键、默认值与校验。
- [x] 更新 `docs/components/context.md` 的前置整形与诊断说明。
- [x] 更新 `docs/guides/integration.md` 的 opt-in 接入与回滚。
- [x] 更新 `docs/mainline-contract-test-index.md` 登记契约测试。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md` 状态。

### Gate evidence

- [x] `go test ./context/assembler/... ./runtime/config/... -count=1` → 通过。
- [x] `openspec validate introduce-context-precompaction-budget-ladder --strict` → valid。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1` → 通过。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1` → 通过。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1` → 通过。
- [x] `pwsh -File scripts/check-docs-consistency.ps1` → 通过。
- [x] `golangci-lint run --config .golangci.yml ./context/assembler/... ./runtime/config/... ./core/types/...` → 0 issues。
- [x] `go test ./... -count=1` → 除 `integration/adapterconformance::TestAdapterConformanceHealthGovernanceMatrixHalfOpenRecovery` 外无新增失败；该用例在干净 `master` worktree 上同样失败，属既有时间敏感/环境问题，与本提案无关。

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
| architecture | 无需文档变更（附理由） | — | context maintainers | 理由：未新增包或依赖方向 |
| components | 修改文档 | `docs/components/context.md` | context maintainers | 前置整形顺序、保护集合与诊断计数 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | context maintainers | 4 个配置键、默认值与校验 |
| contract/API | 修改文档 | `docs/guides/integration.md` | context maintainers | opt-in 接入与 reference-only 边界 |
| diagnostics | 修改文档 | `docs/mainline-contract-test-index.md` | context maintainers | 诊断计数与契约测试登记 |
| examples | 修改文档 | `docs/guides/integration.md` | context maintainers | 默认关闭，现有示例不受影响 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | integration owner | 开启方式与回滚开关 |
| best practices | 修改文档 | `docs/components/context.md` | context maintainers | 正文不保留，使用 digest 重建 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |
