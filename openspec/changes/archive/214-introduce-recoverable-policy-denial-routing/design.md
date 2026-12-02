## Context

`enforceToolSecurityForCalls` 在 sandbox/permission/rate-limit 拒绝时返回 terminal `ClassifiedError`，两个调用点（Stream 逐事件预检、dispatch 前统一检查）都会终止 run。模型无法在下一轮看到拒绝原因。

## Decision

1. `enforceToolSecurityForCalls` 增加返回值 `[]types.ToolCallOutcome`。
2. 当 `security.tool_governance.recoverable_denial.enabled=true` 时，三个策略拒绝分支生成 `ToolCallOutcome` 并继续检查后续调用；否则保持原有 terminal 返回。
3. 拒绝结果的 `Result.Error` 为 `ErrSecurity`、`Retryable=true`，`Details` 包含 `recoverable_policy_denial=true`、`policy_kind`、`reason_code`、`call_id`、`tool`，以及该策略族原有的 bounded 参数。
4. `dispatchReactToolCalls` 过滤被拒调用，只把允许的调用交给 dispatcher；若全部被拒，直接返回结果且不启动 dispatcher。
5. Stream 逐事件预检在可恢复模式下跳过，避免 rate-limit 被消费两次；dispatch 阶段统一执行一次。
6. 时间线对可恢复拒绝记录 `security.policy_denied_recoverable`；`tool.dispatch.completed` 增加 `recoverable_denials`。

## Invariant

- 被拒工具绝不执行。
- 授权判定不变：拒绝仍记录为 deny，只是错误呈现方式不同。
- 默认关闭时，返回值、终态、事件与既有版本一致。
- Run/Stream 产生相同的拒绝结果、工具调用摘要和终态。
- 不新增 terminal state 或 failure family；循环由 `MaxIterations`/`ToolCallLimit` 约束。
- 每个被拒调用只消费一次 rate-limit 配额。

## Failure matrix

| 条件 | 行为 |
| --- | --- |
| `recoverable_denial.enabled=false` | 既有 terminal 行为 |
| 全部调用被拒 | 不启动 dispatcher，返回拒绝 outcomes，run 继续到下一轮模型 |
| 部分调用被拒 | 只 dispatch 允许的调用，拒绝 outcomes 合并返回 |
| 允许的调用失败且 fail-fast | 既有 dispatch error 终态优先，run 终止 |
| 拒绝后模型继续请求同一工具 | 每轮重新判定；总轮次受 `MaxIterations` 约束 |

## Non-Goals

- 不改变 sandbox/permission/rate-limit 的判定规则。
- 不自动重试被拒工具，不绕过审批。
- 不新增 per-run 拒绝计数器或持久化状态。
- 不改变 `ErrSecurity` 的终态映射；该映射仅在未启用可恢复模式时触发。

## Test Plan

- 启用后 permission deny：工具不执行，第二轮模型收到 `ErrSecurity` outcome，run 正常完成。
- 启用后 rate-limit deny：首个调用执行，第二个调用返回拒绝 outcome，run 正常完成。
- Run/Stream 对等：拒绝 outcome、tool call summaries、timeline reason 一致。
- 默认关闭：既有 `TestSecurityPolicyContract*` 仍终止。

## Example Impact Assessment

无需示例变更（附理由）：能力默认关闭；`examples/agent-modes` 语义与标记不变。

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

## Risks / Mitigations

- 风险：拒绝循环消耗迭代预算。缓解：文档要求宿主为可恢复模式设置合理 `MaxIterations`，拒绝结果明确给出改换方案提示。
- 风险：Stream 与 Run 的 rate-limit 计数不一致。缓解：Stream 预检在可恢复模式下跳过，dispatch 统一判定，测试覆盖。
- 风险：宿主把可恢复拒绝误读为授权放行。缓解：`Decision=deny` 与 `recoverable_policy_denial=true` 同时存在，文档明确工具未执行。
