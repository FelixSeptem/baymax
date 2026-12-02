## Implementation Tasks

### Configuration

- [x] 增加 `security.tool_governance.recoverable_denial.enabled` 默认值与 Viper 绑定。

### Runner

- [x] `enforceToolSecurityForCalls` 返回可恢复拒绝 outcomes。
- [x] sandbox / permission / rate-limit 三个拒绝分支支持可恢复模式。
- [x] dispatch 过滤被拒调用、合并 outcomes、处理全拒绝路径。
- [x] Stream 可恢复模式跳过逐事件终止预检。

### Tests

- [x] permission deny 可恢复且工具不执行。
- [x] rate-limit deny 可恢复且首个调用执行。
- [x] Run/Stream 对等。
- [x] 默认关闭保持既有终态。

### Documentation

- [x] 更新 `docs/runtime-config-diagnostics.md`。
- [x] 更新 `docs/components/runner.md`。
- [x] 更新 `docs/guides/integration.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md`。

### Gate evidence

- [x] `go test ./core/runner -run TestSecurityRecoverablePolicyDenial -count=1`。
- [x] `go test ./core/runner -run TestSecurity -count=1`。
- [x] `openspec validate introduce-recoverable-policy-denial-routing --strict`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `golangci-lint run --config .golangci.yml ./core/runner/... ./runtime/config/...`。

## Example Impact Assessment

无需示例变更（附理由）：能力默认关闭；`examples/agent-modes` 语义与标记不变，现有示例不触发可恢复拒绝路径。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `docs/components/runner.md`, `docs/guides/integration.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：runner maintainers
- 验证证据：`go test ./core/runner -run TestSecurityRecoverablePolicyDenial -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | runner maintainers | 理由：未改变模块边界或状态机 |
| components | 修改文档 | `docs/components/runner.md` | runner maintainers | 路由与边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runner maintainers | 配置键与默认值 |
| contract/API | 修改文档 | `docs/components/runner.md` | runner maintainers | 可恢复拒绝字段 |
| diagnostics | 修改文档 | `docs/runtime-config-diagnostics.md` | runner maintainers | reason 与计数 |
| examples | 修改文档 | `docs/components/runner.md` | runner maintainers | 默认关闭 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | integration owner | 开启与回滚 |
| best practices | 修改文档 | `docs/guides/integration.md` | runner maintainers | 预算建议 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 状态登记 |
