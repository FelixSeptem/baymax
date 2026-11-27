# 有界主动驱动示例

该示例串联既有 owner，演示一个**单 session、单 worker** 的宿主侧主动闭环：

`event -> wakeuprouting.Router.Plan -> proactivedriver -> admission -> executor`

示例只用离线 fake：真实的 `orchestration/instanceregistry.MemoryRegistry` 提供亲和，
`proactivedriver.MemoryLedger` 提供进程内幂等；admission 与 executor 由示例实现，
真实宿主应分别委托 `AdmitHostPlan`/runtime input admission 与 runner 执行入口。

## 输出

```
driver.admit session=session-a instance=instance-1 idempotency=wakeup:...
driver.execute session=session-a instance=instance-1
driver.step outcome=executed session=session-a budget=1/2
driver.step.rejected session=session-b reason=no_affinity
driver.side_effects dispatcher=none queue=none ledger=process_local executions=1 duplicates=0
```

第二个事件属于未绑定 session，planner fail-closed 为 `ErrNoAffinity`；驱动不消耗额度、
不认领 ledger、不调用 admission。

## Runtime path

`host trigger -> wakeuprouting.Router -> proactivedriver.Step -> host Admission -> host Executor`

## Boundaries

- 不新建全局 dispatcher、消息总线、队列或跨租户调度；驱动实例由宿主创建并驱动。
- 不做抢占式执行，不重试已 `failed` 或 `succeeded` 的幂等键；崩溃后由宿主用持久 ledger 对账。
- 预算与 ledger 默认进程内，不声明跨进程或 exactly-once；跨实例协调仍需既有 Redis/fencing 证据。
- 驱动只消费 `AdmissionIntent`，不拥有 Session 输入、终态、cursor 或 checkpoint。

## 验证

```bash
go run ./examples/proactive-driver
go test ./orchestration/proactivedriver/... -count=1
```