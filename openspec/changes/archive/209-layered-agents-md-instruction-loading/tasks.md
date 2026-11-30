## Implementation Tasks

### Configuration

- [x] `RuntimeSkillDiscoveryConfig` 新增 `ancestor_layers`、`max_layer_depth`、`global_root` 字段与默认值。
- [x] 新增 viper 默认键与读取逻辑，保持 `env > file > default`。
- [x] 校验：`max_layer_depth` 范围 `0..32`；`global_root` 非空时必须是绝对路径且无 NUL。

### Loader

- [x] 新增 `resolveLayeredDiscoveryRoots`：global → 祖先由外到内 → root，大小写不敏感去重，预算约束。
- [x] 新增 `discoverLayeredByMode`：层内 first-wins、跨层更具体覆盖，输出稳定排序。
- [x] `global_root` 不可读/非目录时 fail-fast，错误前缀固定。
- [x] `skill.discovered` 事件新增 additive 字段 `ancestor_layers`、`layer_count`。
- [x] `ancestor_layers=false` 时保持既有 `discoverByMode` 路径不变。

### Tests

- [x] `skill/loader/loader_layered_test.go`：层序、冲突覆盖、预算、关闭回退、global_root 失败。
- [x] `runtime/config` 测试：默认值、env 覆盖、`max_layer_depth` 超界、相对 `global_root` 拒绝。

### Documentation

- [x] `docs/runtime-config-diagnostics.md`：新增配置键、默认值与校验。
- [x] `skill/loader/README.md`：层序、冲突策略、预算与诊断字段。
- [x] `docs/components/skills.md`：分层职责与默认关闭边界。
- [x] `docs/mainline-contract-test-index.md`：登记新增契约测试。
- [x] `docs/development-roadmap.md` 与 `README.md`：V 项状态。

### Gate evidence

- [x] `go test ./skill/loader/... -count=1`
- [x] `go test ./runtime/config/... -count=1`
- [x] `openspec validate layered-agents-md-instruction-loading --strict`
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`
- [x] `pwsh -File scripts/check-semantic-labeling-governance.ps1`
- [x] `pwsh -NoProfile -File scripts/check-docs-consistency.ps1`（本机 profile 的 `GOROOT` 覆盖问题见 W 项记录）
- [x] `go test ./... -count=1`：`skill/loader`、`runtime/config` 及相关包通过；3 个与本提案无关的环境/既有失败已单独核实：`integration/adapterconformance::TestAdapterConformanceHealthGovernanceMatrixHalfOpenRecovery` 在干净 master 上同样失败（Windows 计时粒度），`runtime/config::TestManagerTeamsInvalidReloadRollsBack` 单独重跑通过，`tool/contributioncheck` 文档夹具为沙箱 TempDir 清理访问拒绝且在非沙箱重跑通过（215.8s）。

## Example Impact Assessment

无需示例变更（附理由）：本能力为 opt-in 且默认关闭，现有示例均未配置 skill discovery，默认值下示例行为不变；新增“分层技能”示例需要额外目录树与隐私边界说明，超出本提案范围。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `skill/loader/README.md`, `docs/components/skills.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：skill loader maintainers
- 验证证据：`go test ./skill/loader/... -count=1`, `go test ./runtime/config/... -count=1`, `openspec validate layered-agents-md-instruction-loading --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | skill loader maintainers | 理由：不新增包或依赖方向，分层逻辑仍在 `skill/loader` |
| components | 修改文档 | `docs/components/skills.md` | skill loader maintainers | 补充分层发现职责与默认关闭边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | 新增 3 个配置键、默认值与校验规则 |
| contract/API | 修改文档 | `skill/loader/README.md` | skill loader maintainers | 固定层序、冲突策略与预算语义 |
| diagnostics | 修改文档 | `skill/loader/README.md` | skill loader maintainers | `skill.discovered` 新增 additive 字段 |
| examples | 修改文档 | `README.md` | skill loader maintainers | 示例清单注明分层发现为 opt-in、未新增示例且默认关闭 |
| CLI/integration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | env 键与 `env > file > default` 说明 |
| best practices | 修改文档 | `docs/components/skills.md` | skill loader maintainers | 建议用当前目录层覆盖、避免在祖先目录放置敏感技能 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | V 项状态与交付范围 |
