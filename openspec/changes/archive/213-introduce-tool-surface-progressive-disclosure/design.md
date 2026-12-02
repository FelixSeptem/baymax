## Context

`tool/schemaaudit` 拥有离线 readiness 契约，并明确“no runtime projection is enabled”。宿主在构造模型请求时仍需要自己决定“展示哪些工具、哪些只展示名称、哪些完全不展示”。本提案把这部分决策收敛为一个纯函数契约，避免每个宿主各写一套不一致的实现。

## Decision

新增 `tool/surfaceprojection.Project(Input) (Result, error)`：

1. 校验版本、快照边界、工具数量、名称/描述长度、schema 字节与 SHA-256 digest。
2. 每个工具必须 `Admitted=true`；否则 fail-fast。
3. 先应用 deny（deny 优先），再应用 allowlist；被排除的工具只出现在 `Denied`。
4. 对剩余工具按 `Name`、`ID` 排序，保证确定性。
5. `DeferSchemas=false` 时全部进入 `Full`；为 true 时，`PreferDeferred` 或超过 `MaxFullSchemas` 的工具进入 `Deferred`。
6. `Deferred` 条目 `SchemaPresent=false`，仍保留 name/description/digest/bytes，供宿主按需二次取 schema。
7. 输出稳定 digest 与 reason codes。

## Invariant

- 输入不接受原始 schema 正文，只接受 digest 与字节数。
- 被 deny 的工具不得出现在 `Full` 或 `Deferred`。
- 同一输入重复调用得到相同排序、相同 reason codes、相同 digest。
- 输出规模受 `MaxTools`、`MaxFullSchemas`、名称/描述/字节边界约束。
- 包内无网络、文件系统、时钟、随机数、模型或 Provider SDK 依赖。

## Failure matrix

| 条件 | 行为 |
| --- | --- |
| 版本不匹配 | `projection_invalid_version` |
| 快照 ID 为空或超长 | `projection_snapshot_overflow` |
| 工具数超过 `MaxTools` | `projection_tool_count_overflow` |
| ID/Name 为空、名称/描述超长、digest 非法 | `projection_invalid_tool` |
| 重复 ID 或 Name | `projection_duplicate_tool` |
| `Admitted=false` | `projection_missing_admission` |
| schema 字节为负或超过 `MaxSchemaBytes` | `projection_schema_overflow` |

## Non-Goals

- 不修改 `core/runner` 或 `core/types`，不直接构造 `ModelRequest`。
- 不调用模型、不执行工具、不写入 `RuntimeRecorder`。
- 不实现按需 schema 拉取；本包只输出“哪些需要按需拉取”。
- 不改变 `tool_schema_projection_readiness.v1` 的结论语义。

## Test Plan

- deny 优先于 allow，且被拒工具不出现在可见集合。
- allowlist 排除未授权工具。
- `DeferSchemas` 下超出 `MaxFullSchemas` 的工具进入 `Deferred`。
- `PreferDeferred` 生效。
- 默认关闭时全部为 `Full`。
- 输入乱序时输出稳定排序与稳定 digest。
- 未准入、重复、版本、数量、schema 越界均 fail-fast。
- 示例可离线运行。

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

## Example Impact Assessment

新增示例

离线示例位于 `examples/tool-surface-projection`，演示 deny 过滤、schema 延迟披露与确定性结果。

## Risks / Mitigations
- 风险：宿主把 `Deferred` 条目当完整 schema。缓解：`SchemaPresent=false` + README 明确说明。
- 风险：deny/allow 名称不匹配导致误放行。缓解：按工具 Name 精确匹配；测试覆盖 deny 优先。
- 风险：输出 digest 随排序漂移。缓解：固定按 Name/ID 排序，测试覆盖重复调用稳定性。
