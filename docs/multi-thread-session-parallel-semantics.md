# 多 Thread 会话并行语义决策

状态：已决策（2026-11-26）。对应 OpenSpec：`multi-thread-session-parallel-semantics`（归档 204）。
本文只冻结语义边界，不改变运行时行为、配置或公开 API。

## 决策

1. **thread 是 session 内的因果 Run 链标识，不是并行执行单元。** thread 参与身份、幂等与可观测关联，不参与实例亲和，也不改变输入、检查点、游标或终态的归属。这与 `orchestration/wakeuprouting` 已归档的结论一致：thread 只改变 routing 身份，不改变 owner 实例。
2. **受支持契约仍是「一个 session 同时最多推进一个 active Run」。** 会话内的顺序推进由 follow-up 串行提升表达；跨会话并行由宿主自行创建不同 session 表达。
3. **session 内并行 thread 在 0.x 显式 unsupported。** runtime 不提供 per-thread 输入 lane、per-thread checkpoint 索引、per-thread cursor 或 session 级并行终态仲裁；也不存在第二套 terminal/decision 语义。
4. **并行能力必须来自既有 owner。** 任务级并行使用 `orchestration/teams` 的 `serial`/`parallel`/`vote`；会话级隔离使用独立 session。teams 的并行能力不等于 session thread 支持，也不得被这样声明。
5. **跨 Run 的会话级一致性不是 runtime 自动保证。** 运行时 `activeRuns` 只按 `runID` 去重并受全局上限约束，不按 session 排队或加锁；同 session 并发策略以 `ProtocolRunAdmission` 投影由 source 显式声明，协议不得自行排队、加锁或分支。宿主若绕过该投影并发提交同 session Run，只能获得单 Run 内部语义，跨 Run 的输入、游标与终态不会被仲裁。

## 现状证据

| 语义域 | 现状 | Owner | 证据 |
| --- | --- | --- | --- |
| active Run 注册 | 按 `runID` 去重 + 全局上限；无按 session 的准入/排队 | `core/runner` | `core/runner/control.go:206` |
| steering | 单个 pending 槽，重复即 backpressure；槽属于 Run 而非 session | `core/runner` | `core/runner/runtime_input.go:106` |
| follow-up | 有界 FIFO，仅由宿主在 idle/terminal 边界显式提升为新的因果 Run | `core/runner` | `core/runner/runtime_input.go:46` |
| checkpoint | 以随机 `CheckpointID` 建索引；`NativeCheckpointRef` 携带 run/session，无 thread | `core/checkpoint`、`core/types` | `core/types/durable_continuation.go:49` |
| event cursor | 每 session 一条，值为 `session:run:seq`，仅 interrupt 时推进 | `core/runner` | `core/runner/realtime.go:560`、`core/runner/cursor_store.go:13` |
| terminal 仲裁 | 每 Run first-terminal-wins，重复幂等、冲突记录 | `core/types` | `core/types/terminal_outcome.go:243` |
| teams 并行/投票 | 自持 `TaskRecord` 与 worker pool，独立聚合；不触碰 runner 输入 lane 或终态 | `orchestration/teams` | `orchestration/teams/engine.go:625` |
| thread 现状 | 仅作为 wakeup routing key 的可选身份分量；不影响 affinity | `orchestration/wakeuprouting` | `orchestration/wakeuprouting/routing.go:42` |

## 若改为「thread = 并行执行单元」的影响清单

该方向不作为当前决策，但重开决策前必须先完成以下四处改造与证据；缺任一项都不得声明支持。

1. **runtime input**：输入 lane 的键需从 `RunID` 变为 `(SessionID, ThreadID)`；每 thread 保留单 steering 槽与有界 follow-up 队列；session 级背压、去重身份与 follow-up 提升语义（thread 内因果续写 vs 跨 thread 派发）必须重新定义，且 `PromoteRuntimeFollowUp` 不得产生两套提升语义。
2. **checkpoint key**：thread 维度需以 additive + nullable 方式进入 `NativeCheckpointRef`、store 索引与 restore resolver，使同 session 多 thread 的恢复材料互不可见；旧 checkpoint 必须能按无 thread 的语义继续恢复。
3. **event cursor**：现为每 session 单值，必须改为 per `(SessionID, ThreadID)`，并同步 interrupt/resume 连续序号校验、TTL、Redis key 与回落规则；迁移或旧值处理必须显式定义，不能静默串台。
4. **terminal arbiter**：每 thread 的 Run 仍复用 first-terminal-wins；session 级终态必须由显式聚合产生并复用既有 arbiter，不得新增平行 terminal state machine。聚合规则（何时、由谁、以什么身份发布 session 终态）需要单独提案。
5. **连带面**：并发准入（`ProtocolRunAdmission` 投影）、诊断字段（`additive + nullable + default`）、mailbox/scheduler claim 身份、实例亲和与恢复证据都需重新评估。

## 负向用例（重开决策的门槛）

- 并行 thread **不得共享** pending steering 槽或 follow-up 队列：否则一个 thread 的输入会应用到另一个 thread 的模型请求。
- 并行 thread **不得共享** terminal outcome：否则一个 thread 终止会结束同 session 的其他 thread。
- 并行 thread **不得共享** session 级 cursor：否则 interrupt resume 会跳到错误 thread。
- 并行 thread **不得共享** checkpoint 索引：否则 restore 会取到另一 thread 的恢复材料。
- **不得用 teams 冒充 session thread**：teams 是 orchestration 层任务并行，自持 `TaskRecord`，不提供 session 输入 lane、游标或终态。
- 在完成上述四项改造并有负向用例测试前，`thread` 只能作为身份/幂等/观测标签使用。

## 宿主指引

- 需要并行推进：使用 `orchestration/teams`（serial/parallel/vote），或为不同并行工作流创建独立 session。
- 需要会话内顺序续写：使用同 session 的 follow-up，由宿主在 idle/terminal 边界提升为下一个因果 Run。
- 需要外部事件唤醒：使用 `orchestration/wakeuprouting` 产出 `AdmissionIntent`；thread 只改变幂等身份，不改变 owner 实例。

## 重开条件

出现真实业务需要同 session 内并行推进，且 teams 与独立 session 两条路径都被证明不可行时，才能重开本决策。重开提案必须同时给出：四处影响面的设计（input/checkpoint/cursor/terminal）、上述负向用例的测试、部署边界与回滚点，并复用既有仲裁与恢复 owner，不得引入平行语义。