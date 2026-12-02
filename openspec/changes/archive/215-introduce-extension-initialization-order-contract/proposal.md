## Why

Claude Code 公开披露的两枚漏洞来自初始化顺序：hooks、MCP server 等扩展可能在信任对话框被接受前执行。Baymax 是 library-first，信任判定属于宿主，但库内没有可校验的顺序契约，宿主只能靠约定保证“先校验配置、再建立信任、再激活扩展、最后暴露工具”。

本提案提供一个纯函数校验器与一份审计文档，让宿主能在 bootstrap 阶段断言该顺序，而不改变既有扩展加载行为。

## What Changes

- 新增 `extension/initorder` 包，拥有 `extension_init_order.v1` 契约。
- `Validate` 接受四个 canonical phase 的有界事件序列：`config_validated → trust_established → extensions_activated → tools_exposed`。
- 拒绝扩展早于信任、工具早于扩展、乱序、重复、缺失、未知 phase 与版本不匹配。
- 新增 `docs/architecture/extension-initialization-order.md`，记录威胁模型、当前实现证据、宿主接入与非目标。
- 不新增运行时配置键，不修改 `runtime/config`、`extension/plugin`、`hookproc` 或 runner 行为。

## Capabilities

### New Capabilities

- `extension-initialization-order`: 可校验的扩展 bootstrap 顺序契约，防止扩展在信任建立前激活。

### Modified Capabilities

- 无。

## Impact

- 代码：新增 `extension/initorder` 纯函数校验器；无外部依赖、无 I/O、无子进程。
- 测试：合法顺序、扩展早于信任、工具早于扩展、缺失、重复、未知、版本、digest 稳定性。
- 文档：新增架构审计页；更新扩展组件页与契约测试索引。
- 兼容性：新增包，不改变既有行为。
- 风险：宿主误以为 `Validate` 成功即代表授权。缓解：文档明确它只校验顺序，不替代授权。
- 回滚：删除新包与文档即可；无持久化迁移。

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
| architecture | 新增文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 顺序、威胁模型、实现证据与非目标 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 引用初始化顺序契约 |
| configuration | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 说明本契约不新增运行时配置键，顺序事件由宿主提供 |
| contract/API | 新增文档 | `extension/initorder/README.md` | extension maintainers | `extension_init_order.v1` 输入输出与错误码 |
| diagnostics | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 说明结果 digest 与错误码由宿主消费，不写 RuntimeRecorder |
| examples | 修改文档 | `docs/components/extensions.md` | extension maintainers | 默认不影响示例运行时路径 |
| CLI/integration | 修改文档 | `docs/architecture/extension-initialization-order.md` | integration owner | 宿主 bootstrap 接入示例 |
| best practices | 修改文档 | `docs/architecture/extension-initialization-order.md` | extension maintainers | 信任先于激活、加载不等于授权 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |
