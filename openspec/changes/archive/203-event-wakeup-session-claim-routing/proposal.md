## Why

Baymax 已有 source adapter、scheduler claim、mailbox claim 和 `orchestration/instanceregistry` 的 session affinity，但缺少一个把「外部事件唤醒 parked session」串起来的组合契约。宿主若要自己拼装，必须同时决定 routing key 形状、affinity 缺失时的行为、幂等身份和「唤醒是否等于执行/ack/推进 cursor」，很容易越权或产生第二套调度语义。

`instanceregistry` 明确只拥有存储与契约，不含路由；`mailbox.AdmitHostPlan` 与 runner runtime input admission 只拥有受理。缺少的是一层只读 planner：把事件转换为确定性 routing key，查出 owner instance，产出可提交给既有 admission 的 intent，并保证自身不执行 handler、不 ack、不推进 cursor。

本提案交付这一层的最小契约与离线组合示例，不引入全局 dispatcher、消息总线或跨租户调度。

## What Changes

- 新增 `orchestration/wakeuprouting`：有界 `Event`、`RoutingKey`（session/thread）、只读 `Affinity`/`Instances` 窄接口、`Router.Plan` 与 `AdmissionIntent`。
- `Router.Plan` 只调用 `ResolveSession` + `List`，不注册、不绑定、不提交 admission、不执行 handler、不 ack、不写 cursor。
- 亲和缺失/目标实例消失/后端不可用分别 fail-closed 为 `ErrNoAffinity`/`ErrAffinityLost`/`ErrAffinityUnavailable`，绝不回退到任意 live 实例。
- `IdempotencyKey` 由 source/event/session/thread 确定性派生，宿主据此做重复唤醒去重。
- 新增 `examples/event-wakeup-routing` 离线示例，演示 bound/unbound 两条路径与 `wakeup.side_effects none` marker。
- 更新架构边界、contract index、roadmap 与 README 阶段快照。

## Capabilities

### New Capabilities

- `event-wakeup-session-claim-routing`: 定义事件唤醒的只读路由计划契约：确定性 routing key、affinity/存活性查询、admission intent 与 fail-closed 边界。

### Modified Capabilities

- 无。`instanceregistry`、`mailbox.AdmitHostPlan` 与 runner runtime input admission 的语义不变；本提案只组合既有只读查询。

## Impact

- 代码：`orchestration/wakeuprouting`（新增）。
- 测试：`orchestration/wakeuprouting/routing_test.go`。
- 示例：`examples/event-wakeup-routing`（新增）。
- 配置/诊断：无新增配置键、QueryRuns 字段或诊断 writer。
- 兼容性：纯新增包；未接入的宿主行为不变。
- 风险：宿主把 intent 当成已受理或已提交。缓解：类型命名与文档固定 `Plan` 只产出计划，提交、ack、cursor 与业务提交均由宿主既有 admission 负责。
- 回滚：删除新增包与示例即可；无持久化格式或运行时状态变更。

## Example Impact Assessment

新增示例：`examples/event-wakeup-routing` 演示事件 → routing key → affinity → admission intent，并断言无执行/ack/cursor 副作用。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-module-boundaries.md`, `examples/event-wakeup-routing/README.md`
- 维护 owner：orchestration maintainers
- 验证证据：`go test ./orchestration/wakeuprouting/... -count=1`, `go run ./examples/event-wakeup-routing`, `bash scripts/check-docs-consistency.sh`, `openspec validate event-wakeup-session-claim-routing`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 新增 wakeuprouting 只读边界 |
| components | 无需文档变更（附理由） | — | orchestration maintainers | 理由：新包为纯 planner，无持久化/配置组件 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 新增唤醒路由契约与测试索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段或 writer |
| examples | 修改文档 | `examples/event-wakeup-routing/README.md` | orchestration maintainers | 新增离线组合示例 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 示例入口与契约测试索引 |
| best practices | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 唤醒 ≠ 执行/ack/commit；无亲和不得回退 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | O 状态与范围 |