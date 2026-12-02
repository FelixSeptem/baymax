## Context

扩展加载与信任建立都由宿主驱动，库内没有统一的 bootstrap 状态机。`extension/plugin` 只校验声明式 bundle；`hookproc` 只在宿主调用时执行；`runtime/config` 在启动和热更新时 fail-fast。缺少的是一个可断言“阶段顺序”的契约。

## Decision

新增 `extension/initorder.Validate(Input) (Result, error)`：

1. 版本必须为 `extension_init_order.v1`。
2. 事件数量有界，每个事件必须有 phase 与 source。
3. phase 只能取 `config_validated`、`trust_established`、`extensions_activated`、`tools_exposed`。
4. `extensions_activated` 之前必须出现 `trust_established`。
5. `tools_exposed` 之前必须出现 `extensions_activated`。
6. 不允许重复、未知、乱序；四个 phase 必须齐全。
7. 合法结果返回稳定 digest 与 canonical order。

## Invariant

- 纯函数：无 I/O、无时钟、无随机数、无子进程、无模型调用。
- 只校验宿主声明的事件，不执行扩展，不替代授权。
- 错误码稳定且可诊断。
- 同一输入得到相同 digest。

## Failure matrix

| 条件 | 错误码 |
| --- | --- |
| 版本不匹配 | `init_order_invalid_version` |
| 未知 phase | `init_order_unknown_phase` |
| 重复 phase | `init_order_duplicate_phase` |
| 缺少 phase | `init_order_missing_phase` |
| 扩展早于信任 | `init_order_extension_before_trust` |
| 工具早于扩展 | `init_order_tools_before_activation` |
| 事件为空/过多/缺少 source | `init_order_invalid_event` |

## Non-Goals

- 不实现信任对话框、签名链或 marketplace。
- 不改变扩展加载、hook 执行或配置校验行为。
- 不新增诊断 writer；结果由宿主决定是否记录。

## Test Plan

- 合法顺序通过且 digest 稳定。
- 扩展早于信任被拒绝。
- 工具早于扩展被拒绝。
- 缺失、重复、未知、版本错误被拒绝。

## Example Impact Assessment

无需示例变更（附理由）：纯校验器，不改变 `examples/agent-modes` 的运行时路径、配置或标记。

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

## Risks / Mitigations

- 风险：宿主把校验成功误当授权。缓解：文档明确校验范围，授权仍由 security/tool governance 负责。
- 风险：宿主不调用校验器，契约形同虚设。缓解：文档给出 bootstrap 接入示例；后续可在宿主侧 gate 中强制。
