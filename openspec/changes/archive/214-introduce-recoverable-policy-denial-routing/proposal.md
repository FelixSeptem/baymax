## Why

当前 sandbox/permission/rate-limit 的策略性拒绝会让整个 run 以 `ErrSecurity` 终止。模型没有机会看到拒绝原因并改换方案，宿主只能在 run 之外重新组织请求。Claude Code 的实践表明：把“策略拒绝”作为一次工具结果反馈给模型，可以在一到两轮内完成自我修正，而不削弱授权边界。

本提案提供 opt-in 的可恢复路由：拒绝仍然是拒绝，工具不会执行，但拒绝原因会作为一次带稳定 reason code 的工具结果进入下一轮模型请求。默认关闭，保持既有终态语义。

## What Changes

- 新增配置 `security.tool_governance.recoverable_denial.enabled`（默认 `false`）。
- 启用后，sandbox deny、permission deny、rate-limit deny 生成 `ToolCallOutcome`（`Class=ErrSecurity`、`Retryable=true`、`Details.recoverable_policy_denial=true`），而不是终止 run；被拒工具不执行。
- 时间线新增跳过原因 `security.policy_denied_recoverable`；`tool.dispatch.completed` 增加 `recoverable_denials` 计数。
- Run/Stream 使用同一 dispatch 路径；Stream 在可恢复模式下跳过逐事件终止预检，避免重复消耗 rate-limit 配额。
- 不新增终态、不改变授权判定、不改变默认行为；自修正循环由既有 `MaxIterations` 与 `ToolCallLimit` 约束。

## Capabilities

### New Capabilities

- `recoverable-policy-denial-routing`: 将策略性工具拒绝表达为可被模型消费的失败结果，同时保留拒绝事实与审计诊断。

### Modified Capabilities

- `runtime-security-policy`: tool governance 增加 opt-in 的可恢复拒绝语义。

## Impact

- 代码：`runtime/config` 新增 1 个配置键；`core/runner` 的 security enforcement 返回类型扩展为携带拒绝结果，dispatch 负责过滤被拒调用并合并结果。
- 测试：默认关闭仍终止；启用后 Run/Stream 对等；permission 与 rate-limit 两类拒绝；工具不执行；诊断 reason code。
- 配置/诊断：新增 1 个 opt-in 配置键与 1 个 timeline 跳过原因；`tool.dispatch.completed` 增加 additive 计数。
- 兼容性：默认关闭，既有行为逐字节不变。
- 风险：模型在拒绝后反复尝试同一工具。缓解：拒绝结果带 `Retryable=true` 与明确 guidance，循环仍受 `MaxIterations`/`ToolCallLimit` 约束；文档要求宿主按需设置预算。
- 回滚：关闭配置即恢复既有终止语义。

## Example Impact Assessment

无需示例变更（附理由）：能力默认关闭；`examples/agent-modes` 的语义与标记不变，现有示例不触发可恢复拒绝路径。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `docs/components/runner.md`, `docs/guides/integration.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：runner maintainers
- 验证证据：`go test ./core/runner -run TestSecurityRecoverablePolicyDenial -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | runner maintainers | 理由：未改变模块边界或主循环状态机 |
| components | 修改文档 | `docs/components/runner.md` | runner maintainers | 可恢复拒绝的路由与边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runner maintainers | 新增配置键、默认值与语义 |
| contract/API | 修改文档 | `docs/components/runner.md` | runner maintainers | `ToolCallOutcome` 的可恢复拒绝字段 |
| diagnostics | 修改文档 | `docs/runtime-config-diagnostics.md` | runner maintainers | timeline reason 与 dispatch 计数 |
| examples | 修改文档 | `docs/components/runner.md` | runner maintainers | 默认关闭，现有示例不受影响 |
| CLI/integration | 修改文档 | `docs/guides/integration.md` | integration owner | 宿主开启方式与回滚 |
| best practices | 修改文档 | `docs/guides/integration.md` | runner maintainers | 预算与重试建议 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态登记 |
