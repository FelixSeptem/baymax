# Baymax 上游发现

本文档是上游能力发现的 provenance 记录。它必须写明观察所用的确切 Baymax 依赖 pin。
来自其他 pin 的 finding 只属于历史背景；不会被静默重放为当前版本的结果。

## 来源（Provenance）

- **当前 Baymax pin：** `v0.0.0-20261103091945-d2e08cd6dc8c`
- **遗留 finding pin（historical/legacy）：** `v0.0.0-20261022053159-3d0ab5949790`
- **遗留状态：** 仅历史/遗留 provenance；它不能证明当前 pin 复现了相同观察。
- **证据类别：** `contract-test` 表示确定性的仓库证据；`integration-test` 表示
  owner 接线与生命周期证据；`deployment-boundary` 表示结果以显式存储 profile 为
  前提；`live-smoke` 表示真实 provider 请求；`skipped-unconfigured` 表示
  live-smoke 前置条件缺失。

下文的当前 pin 记录是一次保守刷新。它不会仅因为存在执行接线、DTO、回调历史或
direct run 就提升某项能力。

## 当前 Pin 的发现

### Child/composer continuation（child/composer 续跑）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`、`deployment-boundary`
- **部署前提：** 显式 child source owner、File 承载的 owner store、native history
  与兼容 executor 位于同一主机；已验证的 profile 为单写者顺序重开。
- **观察结果：** child 执行身份、分配、预算/effect 边界、source 游标，以及
  `input_required`、`approval_required` 与 `budget_exhausted` 的 checkpoint 路径，
  均由 child 契约表示。新进程证据仅存在于已声明的 owner profile。
- **未解决边界：** 其他 owner、跨机器恢复以及任何缺失的暂停专属证据仍为
  `unsupported`；执行接线结果不构成完整的续跑声明。
- **能力后果：** planner 必须让未验证的 child/fanout 单元 fail-closed，且不得将其
  降级为 direct 执行。

### Parallel/vote team continuation（并行/投票 team 续跑）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`、`deployment-boundary`
- **部署前提：** 显式 team source owner 与兼容 File store 位于同一主机；team 恢复
  仅限已验证的单写者/顺序重开 profile。
- **观察结果：** team、成员与聚合/投票 checkpoint 状态保留已结算成员、待处理成员、
  失败、取消、参与者 provenance、聚合策略与 tie-break 证据。终态成员在恢复时不会
  被重复执行。
- **未解决边界：** 该 owner profile 之外的原生暂停/恢复、跨机器协调，以及状态不确定
  的 in-flight 成员，仍为 `unsupported` 或 `recovery-required`。
- **能力后果：** 终态执行证据不能把 `team_parallel` 或 `team_vote` 提升到已声明
  profile 之外，并且 planner 不得静默回退到 direct。

### Source history and projection recovery（Source history 与投影恢复）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`、`deployment-boundary`
- **部署前提：** source owner 显式注入 owner store。普通 FileStore 支持 same-host
  单写者顺序重开；file coordinator 支持 same-host 多实例 fenced CAS。二者都不声明
  跨机器协调。
- **观察结果：** 当 owner 绑定存在时，source 身份、稳定事件身份、source 局部序列、
  不透明游标、保留下限、有界 `ReadAfter`、类型化的 expired 或 gap 错误、幂等 append
  以及投影前崩溃的对账能力均可用。
- **未解决边界：** 多写者跨机器 fencing，以及 source history 与外部投影之间的原子
  提交，均未验证。如果 source store 不可用，owner 必须上报 `recovery-required` 或
  不可用，而不是重跑不确定的 effect。
- **能力后果：** source 回放只读且有界；不能宣称其为通用的多进程持久回放，也不能
  宣称其为 source/投影事务。

### Mailbox lifecycle（Mailbox 生命周期）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`
- **部署前提：** mailbox 拥有准入、租约、ack/requeue、重试、DLQ 与生命周期历史。
  单独的 runner、child、team 或 workflow owner 必须拥有 Agent 续跑。
- **观察结果：** 生命周期回放与调度调用方的逻辑准入是确定性的。租约与投递身份与
  执行 checkpoint 游标保持分离。
- **未解决边界：** mailbox 回放不是 Agent 暂停恢复。不存在隐式的 mailbox 条目到
  checkpoint 绑定、租约转移的 checkpoint 权限，也不存在面向 Agent 的终态/ack 原子性
  契约。
- **能力后果：** 不要从重投、租约回收、回调历史或 mailbox 游标推断 Agent 续跑。
  未来任何 Agent 暂停恢复都需要显式 API 和单独的 finding。

### Native cancellation and timeout（原生取消与超时）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`
- **部署前提：** 原生 owner 安全点与 source 终态证据可用；adapter 的取消/超时行为
  与产品投影持久性分开测试。
- **观察结果：** 原生取消与超时的因果、仲裁和终态顺序在 adapter 边界上是确定性的。
- **未解决边界：** 持久化的产品控制绑定，以及产品控制决策的投影，仍待完成；adapter
  证据不能证明跨 store 的原子终态提交。
- **能力后果：** 在没有 owner 证据时，原生取消/超时结果不得被呈现为完全持久的产品
  控制绑定。

### Native causal retry（原生因果重试）

- **当前 pin 状态：** `limited`
- **证据类别：** `contract-test`、`integration-test`
- **部署前提：** 重试由原生 source owner 准入，并保留因果关系与不可变的先前终态证据。
- **观察结果：** 因果重试事实与不可变的先前终态事实在原生 source 边界上是确定性的。
- **未解决边界：** 持久化的产品重试绑定与任何外部 effect 事务均未验证。source 事实
  不得第二次触发不确定的 effect。
- **能力后果：** 原生因果重试证据本身不能提升产品级重试或 effect 幂等性。

### Provider live-smoke（真实调用冒烟）

- **当前 pin 状态：** `skipped-unconfigured`
- **证据类别：** `live-smoke`
- **部署前提：** 必须在仓库之外提供真实的 OpenAI 兼容 endpoint、model 与 key。任何
  凭据或 endpoint 都不得提交到 fixture 或门禁中。
- **观察结果：** 本次刷新没有 endpoint/model/key 配置，因此 live-smoke 有意保持
  `skipped-unconfigured`。
- **未解决边界：** 未观察到当前 pin 的真实 provider 请求；该状态既不是 Baymax 上游
  缺陷（not a Baymax upstream bug），也不是成功声明。
- **能力后果：** 离线 direct/child/team/workflow/mailbox 证据不能替代真实 provider
  冒烟。在做出任何 live 声明之前，必须另行用已配置的运行覆盖这些 provider 路径。

## 解释规则

上述发现保留了这些否定性结论：执行接线不是续跑恢复；same-host 证据不是跨机器
（cross-machine）支持；source history 与外部投影（source/projection）是两个分离的
非原子（non-atomic）提交；mailbox 生命周期回放不是 Agent
continuation owner；`skipped-unconfigured` 既不是上游失败，也不是通过的 live 测试。
不受支持的能力单元在 planner 中保持 fail-closed。
