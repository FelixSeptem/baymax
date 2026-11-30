# Baymax 契约证据矩阵

**Baymax pin：** `v0.0.0-20261103091945-d2e08cd6dc8c`

本矩阵是[上游发现](upstream/baymax-findings.md)中 provenance 记录在 Baymax 侧的对
应视图。它把执行接线、身份/聚合、续跑恢复、source 回放与投影对账、真实 provider
冒烟分别拆开。一个 `verified` 单元只在该行声明的部署前提内有效；`limited`、
`not-verified` 与 `skipped-unconfigured` 单元都不能提升能力声明。

| 执行形态 / owner | 执行接线 | 身份 / 聚合 / 终态 | 续跑恢复 | source 回放 / 投影 | Provider live-smoke | 部署条件 |
| --- | --- | --- | --- | --- | --- | --- |
| direct runner | verified | verified | 对原生 direct owner 为 verified | limited，仅 source-owner history | skipped-unconfigured | 持久化 profile 需显式 owner store |
| child / composer | verified | verified | limited：child 暂停证据依路径而定 | limited：仅有界 child source 游标与保留 | skipped-unconfigured | 显式 File owner + native history + executor；same-host 单写者顺序重开 |
| `team_parallel` | verified | verified | limited：team checkpoint/恢复绑定 owner/profile | limited：team source 事实，无跨成员全局顺序 | skipped-unconfigured | 显式 team owner；same-host 单写者顺序重开 |
| `team_vote` | verified | verified，含投票 provenance/tie-break | limited：仅已结算成员可恢复；不确定的 in-flight 成员属于 recovery-required | limited：有界 team source history | skipped-unconfigured | 显式 team owner；same-host 单写者顺序重开 |
| workflow | verified | verified | 对已声明的 workflow profile 为 verified | limited：source 拥有的回放与对账 | skipped-unconfigured | file-backed same-host 单写者顺序重开 |
| mailbox lifecycle | verified | 对投递/租约/ack/DLQ 为 verified | 作为 Agent continuation 为 not-verified | 仅对 mailbox 生命周期回放为 verified | skipped-unconfigured | mailbox 保持生命周期 owner；Agent owner 单独存在 |
| native cancellation / timeout | verified | 在原生 source 边界为 verified | 对所有产品控制绑定为 not-verified | 对跨 store 原子投影为 not-verified | skipped-unconfigured | 原生安全点加 source 终态证据 |
| native causal retry | verified | 对 source 因果与不可变先前终态为 verified | 对产品级重试绑定为 not-verified | limited；不重放不确定 effect | skipped-unconfigured | 原生 source owner 与 effect 幂等 owner 保持分离 |
| provider live paths | 本次刷新中 not-verified | 本次刷新中 not-verified | 本次刷新中 not-verified | 本次刷新中 not-verified | skipped-unconfigured | 需要 endpoint、model 与 key |

## 证据维度

- **执行接线**证明某形态可被调用，且失败会路由到预期 owner。它不证明续跑。
- **身份/聚合/终态**证明父/子/成员身份、聚合或投票 provenance 与终态仲裁。它不证明
  新进程 checkpoint 恢复。
- **续跑恢复**要求已持久化的 owner checkpoint、兼容的新进程、针对 `input_required`、
  `approval_required` 与 `budget_exhausted` 的暂停专属证据，以及不重复执行终态 effect。
- **source 回放/投影**要求 source 拥有的稳定身份与游标、有界回放、保留/gap 处理和
  幂等对账。source append 与外部投影是两个分离的非原子提交。
- **Provider live-smoke**要求实际配置的 endpoint/model/key。当前状态是
  `skipped-unconfigured`，既不是成功，也不是上游缺陷。

## source-store 与部署限制

owner 必须显式注入 source history store；runner、child、team、workflow 或 mailbox
source 都不会创建隐式默认值。普通 file history 是 same-host 单写者顺序重开。fenced
coordinator 仅限 same-host 多实例。跨机器协调未经验证，且 source/投影边界是非原子的。
如果 source store 无法读取或对账，结果是 `recovery-required` 或不可用；系统不得从
头重跑不确定的 effect。

Mailbox 生命周期回放使用的游标与 Agent 事件游标相互独立。mailbox 租约或重投不会
声明 Agent checkpoint，mailbox 也不是 Agent continuation owner。不受支持的单元在
planner 中保持 unsupported；不得静默降级为 direct。

## 历史 pin 规则

较早的 finding pin `v0.0.0-20261022053159-3d0ab5949790` 仅属于历史/遗留（historical/legacy）provenance。
在声明当前能力证据时，绝不能用它替代上文的当前 pin。
