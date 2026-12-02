# Runner（运行器）

## 职责

`core/runner` 承担 Run/Stream 主循环、阶段协调和统一终态解析。

## 拥有的事实与状态

请求生命周期、tool-loop 迭代、终态 family/state 和 Run/Stream parity 由 runner 协调；Provider wire facts 不属于 runner。

## 输入 / 输出

输入是宿主 request、context、model/tool capabilities 和 runtime policy；输出是响应、事件、诊断和 terminal outcome。

## 依赖与禁止依赖

可依赖 context、model 抽象、tool 接口和 observability；不得依赖 `mcp/http`、`mcp/stdio` 的 transport 实现。

## 生命周期 / 失败 / 回滚

Admission → context → model → tool loop → terminal。非法 admission 在执行前 fail-fast；终态解析失败回滚到可诊断的失败状态。

## 可观测性

通过 `observability/event.RuntimeRecorder` 写入阶段、工具 attempt/completion 和终态。

## 策略拒绝的可恢复路由

`security.tool_governance.recoverable_denial.enabled=true` 时，sandbox deny、permission deny、rate-limit deny 不会终止 run，而是生成带 `Class=ErrSecurity`、`Retryable=true`、`Details.recoverable_policy_denial=true` 的 `ToolCallOutcome`，在下一轮模型请求中返回。被拒工具绝不执行，`Decision=deny` 与 reason code 仍完整记录。

- 全部调用被拒时不启动 dispatcher，直接返回拒绝结果。
- 部分调用被拒时只 dispatch 允许的调用，拒绝结果合并返回。
- Run 与 Stream 使用同一 dispatch 路径；Stream 在可恢复模式下跳过逐事件终止预检，避免 rate-limit 被消费两次。
- 不新增终态或 failure family；自修正轮次受 `MaxIterations` 与 `ToolCallLimit` 约束。
- 默认关闭，既有终态行为不变。

## 验证 / 来源链接

`go test ./core/runner -count=1`；源代码：[core/runner](../../core/runner/)、[runtime lifecycle](../architecture/runtime-lifecycle.md)、[module ownership](../architecture/module-ownership.md)。
