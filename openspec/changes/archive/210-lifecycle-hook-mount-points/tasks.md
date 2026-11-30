## Implementation Tasks

### Contract

- [x] `extension/plugin.HookSpec` 新增必填 `phase`。
- [x] 新增 `HookPhase*` 常量、`HookPhases()`、`ValidHookPhase()`，覆盖 6 个 canonical phase。
- [x] `ValidateBundle` 缺失 phase → `plugin.missing_field`，非法 phase → `plugin.invalid_field`，字段 `hooks[i].phase`。
- [x] normalize 为小写去空格。

### Example

- [x] `examples/plugin-bundle` hook 声明 `before_acting`，输出 `plugin.hook_phase=before_acting`。
- [x] 示例 README 说明挂点为声明式、不执行 hook。

### Tests

- [x] `TestValidateBundleHookPhase`：缺失、非法、归一化。
- [x] `TestHookPhasesCanonicalMountPoints`：集合、最小挂点、未知值拒绝。
- [x] 既有 bundle 正向用例补齐 phase。

### Documentation

- [x] `docs/components/extensions.md`：挂点集合、错误码与声明式边界。
- [x] `docs/mainline-contract-test-index.md`：登记新增测试。
- [x] `docs/development-roadmap.md` 与 `README.md`：T 项状态。

### Gate evidence

- [x] `go test ./extension/plugin/... -count=1`
- [x] `go run ./examples/plugin-bundle`
- [x] `openspec validate lifecycle-hook-mount-points --strict`
- [x] `pwsh -NoProfile -File scripts/check-openspec-example-impact-declaration.ps1`
- [x] `pwsh -NoProfile -File scripts/check-openspec-documentation-impact.ps1`
- [x] `pwsh -NoProfile -File scripts/check-semantic-labeling-governance.ps1`
- [x] `pwsh -NoProfile -File scripts/check-docs-consistency.ps1`

## Example Impact Assessment

修改示例

`examples/plugin-bundle` 的 hook 声明 `before_acting` 并输出 `plugin.hook_phase=before_acting`，同时声明挂点只做声明、不执行 hook。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/components/extensions.md`, `docs/mainline-contract-test-index.md`, `examples/plugin-bundle/README.md`, `docs/runtime-config-diagnostics.md`, `docs/diagnostics-replay.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：extension maintainers
- 验证证据：`go test ./extension/plugin/... -count=1`, `go run ./examples/plugin-bundle`, `openspec validate lifecycle-hook-mount-points --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | extension maintainers | 理由：不新增包或依赖方向，phase 只是既有组合层字段 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 增加挂点集合、稳定错误码与声明式边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | extension maintainers | 说明 bundle hook phase 复用既有 lifecycle phase 词表，无新增配置键 |
| contract/API | 修改文档 | `docs/components/extensions.md` | extension maintainers | `HookSpec.phase` 必填与取值契约 |
| diagnostics | 修改文档 | `docs/diagnostics-replay.md` | extension maintainers | 说明 phase 声明不是诊断事件源 |
| examples | 修改文档 | `examples/plugin-bundle/README.md` | extension maintainers | 示例声明 before_acting 与新输出行 |
| CLI/integration | 修改文档 | `examples/plugin-bundle/README.md` | extension maintainers | `go run ./examples/plugin-bundle` 期望输出更新 |
| best practices | 修改文档 | `docs/components/extensions.md` | extension maintainers | 挂点声明不等于执行接线 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | T 项状态与范围 |
