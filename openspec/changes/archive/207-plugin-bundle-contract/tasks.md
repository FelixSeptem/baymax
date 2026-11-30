## Implementation Tasks

### Bundle and namespace

- [x] 新增 `extension/plugin`：`Bundle`/`HookSpec`/`ToolSpec`/`MCPServerSpec` 与有界校验。
- [x] `ValidateBundle` 校验名称、版本、compat、source、数量与字节上限，并拒绝 hook/tool 重名。
- [x] `Descriptors()` 复用 `extension.Descriptor` 生成 `<bundle>-<hook>` / `<bundle>-<tool>`。
- [x] `ToolName` 返回 `plugin:<bundle>:<tool>`，并由 `Resolve` 覆盖跨 bundle 坍缩冲突。

### Lock

- [x] 新增 `Lock`/`LockedPlugin`、`LoadLock`、`Save`（临时文件 + rename）。
- [x] `Save` 前整体校验；plugins 按 name 稳定排序。
- [x] `VerifyLockedDigest` 对 digest 不一致 fail-closed（`plugin.digest_mismatch`）。

### Hook process

- [x] 新增 `extension/plugin/hookproc`：`Config`/`Runner`/`Call` 与单行 JSON 协议。
- [x] 复用 `extension.Execute` 做 timeout/panic/failure policy 分类；argv-only，禁止 shell。
- [x] 输出字节上限与严格 JSON 解析；非 0 退出、非法 decision、溢出一律 fail-closed。

### Tests and example

- [x] `bundle_test.go`、`lock_test.go`、`hookproc/runner_test.go` 覆盖正向/负向/边界。
- [x] 新增 `examples/plugin-bundle` 与 README，输出 `plugin.marketplace=none`、`plugin.dynamic_loading=none`。

### Documentation

- [x] 更新 `docs/components/extensions.md`、`docs/runtime-module-boundaries.md`、`docs/mainline-contract-test-index.md`、`docs/runtime-config-diagnostics.md`、`docs/diagnostics-replay.md`、`docs/development-roadmap.md` 与 `README.md`。
- [x] 恢复上游 findings 与 runtime 兼容窗口文档中被翻译丢失的门禁英文标记（`historical/legacy`、required finding rows、`cross-machine`/`source/projection`/`non-atomic`、compatibility-window 三条规则）。
- [x] 运行门禁并记录结果。

### Gate evidence

- `openspec validate plugin-bundle-contract --strict` → 通过。
- `go test ./extension/plugin/... -count=1` → 通过（含 `-race`）。
- `go run ./examples/plugin-bundle` → 通过，输出 `plugin.marketplace=none`、`plugin.dynamic_loading=none`。
- `pwsh -File scripts/check-docs-consistency.ps1` → 通过。
- `pwsh -File scripts/check-repo-hygiene.ps1`、`check-semantic-labeling-governance.ps1`、`check-openspec-example-impact-declaration.ps1`、`check-openspec-documentation-impact.ps1`、`check-openspec-roadmap-status-consistency.ps1`、`check-upstream-findings-current-pin-contract.ps1` → 通过。
- `pwsh -File scripts/check-extension-lifecycle-contract-replay.ps1`、`check-external-extension-authoring-conformance.ps1`、`check-hooks-middleware-contract.ps1` → 通过。
- `go test ./... -count=1` → 首轮仅 `TestMultiAgentSharedContractSnapshotPass` 失败（翻译丢失兼容窗口英文标记），修复后全量通过（归档后重跑 `tool/contributioncheck` 242s 通过）。
- `go test -race ./... -count=1` → 归档前仅 `TestReleaseStatusParityDocsConsistency` 因“提案已完成但仍在 roadmap 进行中”时序失败，其余包全部通过；归档后 `go test -race ./tool/contributioncheck` 与 `-race ./extension/plugin/...` 均通过。
- `golangci-lint run ./extension/plugin/... ./examples/plugin-bundle/...` → 0 issues；全仓 lint 仍存在与本提案无关的既有 gofmt/staticcheck 违规。
- `check-go-file-line-budget.ps1` → `tool/local/registry.go` 1204 行既有违规（HEAD 同为 1204 行），与本提案无关。

## Example Impact Assessment

新增示例

`examples/plugin-bundle`。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/components/extensions.md`, `docs/runtime-module-boundaries.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-config-diagnostics.md`, `docs/diagnostics-replay.md`, `docs/development-roadmap.md`, `examples/plugin-bundle/README.md`
- 维护 owner：extension maintainers
- 验证证据：`go test ./extension/plugin/... -count=1`, `go run ./examples/plugin-bundle`, `pwsh -File scripts/check-docs-consistency.ps1`, `openspec validate plugin-bundle-contract --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | extension maintainers | 新增 extension/plugin 组合层与 hookproc 子进程边界 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 补充插件包清单、命名空间与锁文件职责 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | 说明无新增配置键，仅新增 plugin.* reason code |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | extension maintainers | 登记 bundle/lock/hookproc 契约测试与聚焦命令 |
| diagnostics | 修改文档 | `docs/diagnostics-replay.md` | runtime maintainers | 说明插件包 fixture 为只读契约证据，不是持久化事件源 |
| examples | 新增文档 | `examples/plugin-bundle/README.md` | extension maintainers | 新增离线示例与副作用声明 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | extension maintainers | 示例入口与聚焦测试命令 |
| best practices | 修改文档 | `docs/components/extensions.md` | extension maintainers | 固定“准入不等于安装”和 argv-only 子进程约束 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态与范围边界 |
