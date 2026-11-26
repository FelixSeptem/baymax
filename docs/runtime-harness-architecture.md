# 运行时 Harness 架构

更新时间：2026-11-26

> 本文档是运行时 Harness 的 canonical 总览入口。模块级 README 与主题文档应引用本页，不重复维护平行架构叙述。

## 1. 目标与边界

Runtime Harness 负责把 `Run/Stream` 主循环、工具调度、配置治理与可观测性连接为一个可回归、可回放、可审计的执行平面。

硬约束：

- 不改变 `Run/Stream` 终态语义一致性。
- 运行时配置优先级固定为 `env > file > default`。
- 非法配置与非法热更新必须 fail-fast，并保持原子回滚。
- 运行态诊断写入走 `observability/event.RuntimeRecorder` 单写入口。

## 2. 架构主链

读者先从[架构总览](architecture/overview.md)建立模块关系，再用[运行生命周期](architecture/runtime-lifecycle.md)理解一次执行；本页补充 Harness 的状态表面、治理和验证面，不重新定义 source owner 的 contract。

### 2.1 状态表面

- `core/runner`：主循环状态机（迭代、终态、取消传播、回压）。
- `runtime/config`：配置快照、热更新、readiness 校验。
- `runtime/diagnostics`：run/timeline/query 读取面与聚合读取 API。
- `context/journal` 与 spill 文件后端：上下文演进与回放可追溯面。
- `observability/event`：结构化事件、RunFinished payload 与 recorder 对接。

### 2.2 引导与传感

- 策略引导：fail-fast / best-effort、backpressure、retry、timeout、admission。
- 传感指标：timeline reason、diagnostics 聚合、taxonomy 分类、基准回归指标。
- 语义守恒：Run/Stream parity、replay idempotency、contract suite 稳定性。

### 2.3 工具中介层

- `tool/local`：本地工具注册、参数校验、调度策略。
- `mcp/http`、`mcp/stdio`：远程工具传输与统一错误语义。
- `orchestration/*`：teams/workflow/composer/scheduler 的跨执行形态编排。
- `model/*`：provider 适配、能力探测与失败归一化。

### 2.4 熵控制

- 确定性边界：状态转移顺序、终态优先级、事件因果链。
- 失败收敛：fail-fast、回滚、可降级路径与默认值策略。
- 漂移阻断：命名治理 gate、语义等价强校验、行数预算与债务不扩张门禁。

### 2.5 离线场景测试支持

- `integration/scenariosimulation` 提供版本化、有界、reference-first 的 Scenario、Run Result、纯函数 evidence verifier 与 fixture replay；只可由集成测试和 test-support 使用。
- `integration/scenariosimulation.Builder` 仅把受控输入映射到 `integration/fakes`；运行顺序、policy、取消传播、completion safe-point 和 terminal 仍由现有 owner 决定。
- 此能力不提供生产 executor，不访问 live provider、network、Git、workspace 或 hosted state，不保存 transcript/body/credentials，不拥有 RuntimeRecorder 写入口。
- Execution、evidence、business outcome、release admission 分轴表达；缺失事实使用 `indeterminate`，仿真不得推断宿主业务 Outcome。

## 2.6 宿主边界与来源所有权

- 宿主/集成层拥有 credential、网络、持久化、业务授权、effect 幂等/CAS 与最终业务提交。
- Runner、workflow、scheduler、mailbox、tool 与 provider owner 产出各自的生命周期事实与终态证据。
- Adapter 与 diagnostics 投影或关联事实；它们不创建第二套队列、journal、恢复状态机或终态 reducer。
- 只读历史 replay 不能调用 `Run`、`Stream`、retry、resume、restore、model、tool、ack、nack 或业务提交。

这些规则解释了为什么某个包可以暴露 DTO 或 callback，却不宣称持久历史或延续恢复。支持矩阵与当前限制见[集成指南](guides/integration.md)。

## 2.7 持久性与恢复保证矩阵

本表是宿主判断「某项能力是否可恢复、由谁保证、在哪个部署 profile 下成立」的单一入口。每行只汇总既有 owner contract 的结论并链接权威文档；错误分类、字段上限、retention 数值和测试步骤以链接目标为准，不在本页复制。未列入本表的 `execution form × pause reason × owner store` 组合默认 unsupported，必须返回 typed `unsupported_capability` 或 `recovery-required`，不得从 package、DTO、示例或 replay 推断恢复能力。

| 能力 / owner | 稳定身份 | 持久记录 | Claim / Fencing | Replay / 游标 | 可恢复范围 | 明确不保证 | 权威证据 |
| --- | --- | --- | --- | --- | --- | --- | --- |
| direct runner native continuation | Run/Session + checkpoint ID/version/digest + source generation | `native_continuation.v1` 与 source-owned private material；store 必须显式注入 | atomic claim + generation/state/expiry 重检；宿主恢复前重新授权 | timeline/event replay 只读 | 同机单写、跨进程顺序重开；`input_required`、`approval_required`、`budget_exhausted` | 跨机器/多写者；业务提交；用 metadata 或相同 RunID 替代 continuation | [宿主恢复准入](guides/host-resume-admission.md) |
| 长耗时工具恢复（declared tool resume） | tool name + run/session + iteration/callID + opaque `safe_point` | 无独立持久记录；复用 runner checkpoint 材料与 tool outcomes | 无独立 claim；沿用 runner checkpoint claim/generation | 无独立游标；恢复只重放 pending calls | 工具实现 `ResumeSpec()` 声明 `checkpoint` 边界且 safe point 被覆盖，同时满足既有 runner restore 前提；Run/Stream 一致 | 未声明、声明非法或 safe point 未覆盖一律 fail-closed 且不写 checkpoint；不重跑已完成 effect 不等于 exactly-once；自定义 dispatcher 必须自行调用 `types.NegotiateToolResume` | [tool/local README](../tool/local/README.md)、[contract index](mainline-contract-test-index.md) |
| child / composer | child run/task/attempt + graph generation + source cursor | `ChildContinuationStore`；FileStore 同机单写 | 原子 claim + fence + digest 校验 | native history cursor 绑定 checkpoint digest | 同机单写；三类 pause cell | 重跑 parent；用 history replay 驱动 child 执行；owner/history/executor 缺一时 unsupported | [composer](../orchestration/composer/README.md) |
| team parallel/vote | team policy digest + member identity + vote provenance | `TeamContinuationStore`；Memory 仅进程内 | duplicate claim + policy/binding 校验 | policy-bound replay；tie-break 参与证据 | 同机单写；completed/pending member | ambiguous in-flight member；跨机器；借用 child/workflow 能力 | [teams](../orchestration/teams/README.md) |
| workflow | graph ID/version/digest + step identity | `FileWorkflowContinuationStore` | manifest/binding/digest/expiry + atomic claim | 只读历史；completed step 不重跑 | 同机单写；三类 pause reason | team/mailbox/planbridge resumed；跨机器 | [workflow](../orchestration/workflow/README.md) |
| mailbox | message/delivery/lease/attempt + host-plan/checkpoint | Memory/File/Redis store；Redis 以状态文档 + 分布式锁持久化 | lease + generation；Redis 变更走分布式锁 | 1024 条 retained history；after-position cursor | FileStore 同机单写；handler safe point 需显式 worker/resumer/revalidator | lifecycle continuation ≠ handler execution；mailbox history 不声明跨机器 restore；投递 ≠ 业务提交 | [mailbox](../orchestration/mailbox/README.md) |
| scheduler | task/attempt + lease generation | Memory/File store | lease + stale-attempt rejection | snapshot reconciliation | 同机 profile | multi-writer/cross-machine claim；terminal ≠ 业务提交 | [scheduler](../orchestration/scheduler/README.md) |
| source history | SourceRef + stable event identity + sequence | Memory（进程内）/ File journal + 可选 projection ledger | writer fence；File 同机单写 | bounded `ReadAfter`；floor/expired/gap typed error | 同机单写、顺序重开 | execution restore；跨机器；replay 侧 effect | [history](../core/history/README.md) |
| source coordination | owner namespace + writer ID + fence + revision | Memory/File/Redis | lease + fence + revision CAS | 不适用 | Memory/File 同机；Redis cross-machine 仅在显式配置且 ping/lease 可读时 | 静默降级；无独立锁 + CAS 证据声明 cross-machine | [Redis 协调指南](redis-coordination-guide.md) |
| instance registry | instance ID + session ID | Memory/Redis | 心跳 TTL + session affinity binding | 不适用 | Redis 跨实例归属查询 | HTTP/LB/路由本体；执行或恢复 | [Redis 协调指南](redis-coordination-guide.md) |
| realtime cursor | session ID + cursor | Memory/Redis `CursorStore` | 不适用 | `after_cursor` catch-up → live handoff + dedup | Redis 跨实例游标存储 | execution restore；把 cursor 当 exactly-once | [realtime-interrupt-resume](../examples/agent-modes/realtime-interrupt-resume/README.md) |
| 只读 replay 观察面 | source event identity | 各 source 的 retained history | 不适用 | 只读、有界、可重放 | 已声明 history 的 source | 触发 Run/Stream/retry/resume/ack/nack/tool/model；替代 execution restore | 本页 2.6、[主线索引](mainline-contract-test-index.md) |

### 2.7.1 固定保证语义

- **连续性 ≠ 成功**：restore 只续执行，不证明业务 effect 已提交；宿主必须在实际 effect/commit gate 再次 CAS。
- **at-least-once ≠ exactly-once**：mailbox、scheduler 和 outbox 都保留重复可能；幂等由宿主 effect key/CAS 负责。
- **replay ≠ restore**：history replay 只读，不能触发 Run/Stream/retry/resume/ack/nack/tool/model，也不能替代 execution restore。
- **checkpoint ≠ authorization**：恢复前必须重新校验当前 authority、revision、scope 和 effect binding，历史 digest 本身不构成权限。
- **accepted / admitted ≠ committed**：admission、ack 或 terminal 只表达各自 owner 的生命周期事实，不等于业务提交。

### 2.7.2 维护规则

- 新增或修改 owner 能力时，必须在同一 PR 更新对应矩阵行和权威证据链接。
- `cross_machine` 只有在显式配置分布式协调器、连通性可验证且存在独立锁 + CAS/fencing 证据时才可声明；Memory/File 默认保持同机单写、顺序重开。
- 矩阵不改变任何 `Supported` 判定；它只汇总 owner 结论，发现冲突时以 owner contract 和 gate 证据为准。

## 3. 契约与门禁映射

| 关注面 | 规范文档 | 主要门禁 / 测试套件 |
| --- | --- | --- |
| 配置键、诊断字段与迁移映射 | `docs/runtime-config-diagnostics.md` | `scripts/check-docs-consistency.*`、`go test ./runtime/config ./runtime/diagnostics` |
| 模块依赖边界 | `docs/runtime-module-boundaries.md` | `scripts/check-runtime-boundaries.*` |
| 主线 contract -> 测试映射 | `docs/mainline-contract-test-index.md` | `go test ./tool/contributioncheck -run TestMainlineContractIndexReferencesExistingTests` |
| 运行时能力路线与状态口径 | `docs/development-roadmap.md` | `scripts/check-docs-consistency.*`（pre-1 governance 校验） |
| 命名治理（语义命名/历史编号） | `openspec/governance/semantic-labeling-*.{yaml,csv}` | `scripts/check-semantic-labeling-governance.*` |
| 大文件拆分治理 | `openspec/governance/go-file-line-budget-*.{env,csv}` | `scripts/check-go-file-line-budget.*`、`scripts/check-go-split-semantic-equivalence.*` |

## 4. 维护约定

- 新增运行时架构叙述时，优先更新本页，再由其他文档链接引用。
- 若 contract/gate 路径发生变化，必须在同一 PR 同步更新本页映射表。
- 任何“语义不变重构”都应附带对应强校验结果（Run/Stream parity、replay、受影响 contract suites）。
