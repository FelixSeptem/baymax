## Implementation Tasks

### Contract

- [x] 新增 `tool/surfaceprojection` 包与 `tool_surface_projection.v1` 类型。
- [x] 实现版本/边界/准入/重复/schema 校验与 fail-fast 错误码。
- [x] 实现 deny/allow 预过滤、确定性排序、延迟披露与稳定 digest。

### Tests

- [x] deny 优先且不泄漏到可见集合。
- [x] allowlist 排除未授权工具。
- [x] `DeferSchemas` 溢出与 `PreferDeferred`。
- [x] 默认关闭全部完整披露。
- [x] 乱序输入稳定排序与稳定 digest。
- [x] 未准入/重复/版本/数量/schema 越界 fail-fast。

### Example

- [x] 新增 `examples/tool-surface-projection` 并验证离线运行。

### Documentation

- [x] 新增 `tool/surfaceprojection/README.md`。
- [x] 更新 `docs/components/tools.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md`。

### Gate evidence

- [x] `go test ./tool/surfaceprojection/... -count=1` → 通过。
- [x] `go run ./examples/tool-surface-projection` → 输出 projected/full=1/deferred=1/denied=1。
- [x] `openspec validate introduce-tool-surface-progressive-disclosure --strict`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `golangci-lint run --config .golangci.yml ./tool/surfaceprojection/...` → 0 issues。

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
| architecture | 无需文档变更（附理由） | — | tool maintainers | 理由：新包无反向依赖 |
| components | 修改文档 | `docs/components/tools.md` | tool maintainers | 工具面投影职责与边界 |
| configuration | 修改文档 | `tool/surfaceprojection/README.md` | tool maintainers | Policy 字段与默认值 |
| contract/API | 新增文档 | `tool/surfaceprojection/README.md` | tool maintainers | 输入输出与 reason codes |
| diagnostics | 修改文档 | `tool/surfaceprojection/README.md` | tool maintainers | 错误码与 reason codes |
| examples | 新增文档 | `examples/tool-surface-projection/README.md` | tool maintainers | 离线示例 |
| CLI/integration | 修改文档 | `docs/components/tools.md` | integration owner | 宿主接入顺序 |
| best practices | 修改文档 | `docs/components/tools.md` | tool maintainers | deny 先行与延迟条目边界 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |
