## Implementation Tasks

### Contract

- [x] 新增 `extension/initorder` 包与 `extension_init_order.v1` 类型。
- [x] 实现四阶段 canonical 顺序校验与稳定错误码。
- [x] 返回稳定 digest 与 canonical order。

### Tests

- [x] 合法顺序通过。
- [x] 扩展早于信任被拒绝。
- [x] 工具早于扩展被拒绝。
- [x] 缺失、重复、未知、版本错误被拒绝。
- [x] digest 稳定。

### Documentation

- [x] 新增 `docs/architecture/extension-initialization-order.md`。
- [x] 更新 `docs/components/extensions.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md`。

### Gate evidence

- [x] `go test ./extension/initorder/... -count=1`。
- [x] `openspec validate introduce-extension-initialization-order-contract --strict`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `golangci-lint run --config .golangci.yml ./extension/initorder/...`。

## Example Impact Assessment

无需示例变更（附理由）：这是纯校验器，不改变 `examples/agent-modes` 的运行时路径、配置或标记。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`extension/initorder/README.md`, `docs/architecture/extension-initialization-order.md`, `docs/components/extensions.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：extension maintainers
- 验证证据：`go test ./extension/initorder/... -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 新增文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 顺序、威胁模型与证据 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 引用契约 |
| configuration | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 不新增配置键，顺序事件由宿主提供 |
| contract/API | 新增文档 | `extension/initorder/README.md` | extension maintainers | 输入输出与错误码 |
| diagnostics | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | digest 与错误码由宿主消费，不写 recorder |
| examples | 修改文档 | `docs/components/extensions.md` | extension maintainers | 不影响示例运行时 |
| CLI/integration | 修改文档 | `docs/architecture/extension-initialization-order.md` | integration owner | 宿主接入示例 |
| best practices | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 信任先于激活 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 状态登记 |
