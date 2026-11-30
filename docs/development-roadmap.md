# 开发路线图

更新时间：2026-11-30

Baymax 提案发现与实施入口。按状态区确认当前工作，再按候选表判断是否有证据可启动；详细契约、任务和历史证据见 [OpenSpec changes](../openspec/changes/)、[归档索引](../openspec/changes/archive/INDEX.md) 与 [mainline contract test index](mainline-contract-test-index.md)。

## 版本阶段口径（延续 0.x）

Baymax 处于 pre-`1.0.0` 阶段，不做 `1.0.0` / prod-ready 承诺。允许新增能力型提案；新增提案准入规则（0.x 阶段）要求先确定 owner、`Why now`、最小失败复现、部署范围、风险/回滚、文档影响与验证命令。提案范围限于契约一致性、可靠性与安全、质量门禁回归治理或外部接入 DX。

## 当前状态

已归档 211：`model-visible-provenance-invariant` 把「模型可见条目必须有可校验 provenance」升级为运行时不变量。此前归档 210 的 `lifecycle-hook-mount-points` 为插件包 hook 增加 canonical 生命周期挂点声明。此前归档 209 的 `layered-agents-md-instruction-loading` 交付 opt-in 的 AGENTS.md 分层发现（全局 → 父目录由外到内 → 当前目录，当前目录最高优先级，层数受预算约束）。此前归档 208 的 `compaction-retained-reasoning-audit` 固定了上下文压缩的保留边界（只重写消息正文；system/protected 原样保留；plan notebook 与推理摘要不在压缩输入中），并交付契约测试与证据文档。此前归档 207 的 `plugin-bundle-contract` 已交付插件包清单、命名空间、锁文件原子应用与 argv-only 子进程 hook。更早归档 196 的 `deployable-source-history-store-contract` 已交付显式 source-owner store binding、same-host multi-instance fencing/CAS、稳定事件 identity 的幂等 append、有界 replay 与 projection reconciliation；跨机器协调和 source/projection 原子提交继续明确为 unsupported。范围和验证证据见 [归档索引](../openspec/changes/archive/INDEX.md)。此前归档 195 的 `team-native-continuation-checkpoint-restore` 已完成 parallel/vote team 的 source-owned checkpoint/restore 证据与 same-host 能力边界。

- 已归档：
  - `long-running-tool-resume-capability-negotiation`（N；归档 202；工具通过可选 `ResumeSpec()` 显式声明可恢复边界，`tool/local` 在结果边界 fail-closed（`reason_code=tool_resume_unsupported`）且不写 checkpoint；声明通过后复用既有 `native_continuation.v1` 材料，已完成 effect 不重跑，不承诺 exactly-once；不新建执行队列或 effect 账本）。
  - `durability-recovery-guarantee-matrix`（M；归档 201；在运行时 Harness 架构文档新增持久性与恢复保证矩阵，只汇总既有 owner contract 的恢复范围、部署边界和证据路径，无运行时行为变更）。
  - `child-composer-continuation-contract`（F；归档 194；child continuation 仅在显式 File owner + native history + executor 下声明，验证 profile 仍为 same-host/single-writer/sequential reopen）。
  - `refresh-upstream-findings-current-pin`（归档 197；以当前 pin 固化 upstream findings、Baymax contract evidence、部署边界和 provider live-smoke 的 `skipped-unconfigured` 规则；不提升 unsupported capability）。
  - `mailbox-agent-pause-restore-boundary`（I；归档 198；显式 continuation worker、durable FileStore、registered resumer/revalidator 可声明 same-host/single-writer/sequential-reopen 范围内的三类 Agent handler pause restore；默认 worker 与 lifecycle replay 仍不是 Agent checkpoint owner）。
  - `introduce-mainstream-sandbox-executor-backends`（K；归档 199；把 e2b、open-sandbox、anthropics/sandbox-runtime 映射到既有 canonical `oci_runtime`，提供 `adapter/sandboxexternal` 实现、config 注册与 fail-fast 校验、runtime×kind 冻结失败分类矩阵与 onboarding 示例；默认 `Disabled`，仍不声明本仓自带生产级隔离执行器）。
  - `redis-message-bridge-cross-instance`（L；归档 200；`core/sourcecoordination.Redis` 租约/fence/CAS、`orchestration/mailbox.RedisStore`（mailboxState 复用 + 分布式锁）、`core/runner.CursorStore`（memory 默认 + redis 注入 + 回落）、`orchestration/instanceregistry`（心跳 TTL + session affinity）、`runtime.coordination.*` 配置域、`check-redis-coordination-contract` gate、`examples/redis-cross-instance` 示例；默认姿态不变，未配置 Redis 时 `cross_machine` 保持 unsupported fail-closed）。
- `event-wakeup-session-claim-routing`（O；归档 203；新增 `orchestration/wakeuprouting` 只读 planner：事件 → 确定性 session/thread routing key → affinity/liveness 查询 → `AdmissionIntent`；无亲和或目标消失 fail-closed（`ErrNoAffinity`/`ErrAffinityLost`/`ErrAffinityUnavailable`），不执行 handler、不 ack、不推进 cursor，不建全局 dispatcher 或消息总线）。
- `multi-thread-session-parallel-semantics`（P；归档 204；只做语义决策：thread = session 内因果 Run 链，session 单 active Run；会话内并行 thread 在 0.x 显式 unsupported，并行走 teams 或独立 session；交付反向决策影响清单与负向用例，不改代码）。
- `bounded-proactive-trigger-loop`（Q；归档 205；宿主侧单 worker 有界驱动：trigger → wakeup plan → admission → execute；进程内幂等与窗口预算，planner 错误不认领、rejected 不执行、预算耗尽不消费 trigger；不建全局 dispatcher/队列/终态）。
- `outbound-notification-delivery-port`（R；归档 206；reference-only 出站 descriptor + 最小 webhook `DeliverySink`；2xx 送达，408/429/5xx 与网络错误有界重试、其他状态终态；错误与日志脱敏；不建 notification service/账本，不承诺 exactly-once）。
- `plugin-bundle-contract`（S；归档 207；插件包清单 + 命名空间 + 锁文件原子应用 + argv-only 子进程 hook；不做 marketplace、动态加载与签名信任链）。
- `compaction-retained-reasoning-audit`（W；归档 208；核查上下文压缩对 React Plan Notebook 与推理状态的保留边界：压缩只重写消息正文，system/protected 原样保留，plan notebook 属 runner 控制面、推理摘要只走事件流，均不在压缩输入中；交付证据文档与契约测试，不改运行时行为）。
- `layered-agents-md-instruction-loading`（V；归档 209；opt-in 的「全局 → 父目录由外到内 → 当前目录」分层技能发现：当前目录最高优先级、同名技能由更具体的层覆盖、层数受 `max_layer_depth` 预算约束；默认关闭，既有行为不变）。
- `lifecycle-hook-mount-points`（T；归档 210；插件包 hook 新增必填 `phase`，复用运行时 6 个 lifecycle phase 作为声明式挂点；`before_acting`/`after_acting`/`before_reply` 覆盖工具前后与终态前；不执行 hook、不引入第二套终态语义）。
- `model-visible-provenance-invariant`（X；归档 211；宿主 resolver 实现 `ProvenanceResolver` 时，每个模型可见条目必须有 reference/digest/length 可校验 provenance；缺失、结构非法或漂移以稳定分类 fail-closed 且不部分注入；记录不保留原文、不构成授权或业务提交）。
候选方向见 [待实施方向与已交付基线](#待实施方向与已交付基线) 中标注「候选」的行；候选不进入当前状态，避免与 active change 权威来源混淆。

状态唯一来源：active change 以当前分支 `openspec list --json` 为准，已归档 change 以 [archive index](../openspec/changes/archive/INDEX.md) 为准。状态含义：需求触发=缺稳定失败复现；起草中=OpenSpec 尚未满足 `applyRequires`；可实施=owner、复现、部署范围、验证和回滚齐备；已归档=实现、门禁和索引完成。

## 待实施方向与已交付基线

| 候选 / 触发信号 | Owner / 第一检查 | 最小复现与首批实施方向 | 停止线 / 未成立时 | OpenSpec |
| --- | --- | --- | --- | --- |
| **A / 已归档 189**<br>恢复授权 provenance 与 revalidation | 宿主需要在 continuation restore 前说明原授权依据、当前 authority/scope/revision/effect binding 是否仍有效，且现有 source checkpoint 证据不能完整回答该问题。 | `core/types`、`core/runner`、host resume admission owner；构造已归档 checkpoint，在 authority、write scope、plan revision 或 source listen scope 变化后请求恢复，断言副作用前拒绝、checkpoint 未消费且返回稳定分类。已交付可选 admission provenance、fresh revalidation 与 replay/gate，作为后续方向的恢复授权基线。 | 不新建全局授权服务、业务账本或跨 source 身份映射；不能由 callback、DTO、复用 RunID 或 observer event 推断授权。 | [host-authorization-provenance-and-resume-revalidation](../openspec/changes/archive/189-host-authorization-provenance-and-resume-revalidation/) |
| **B / 已归档 190**<br>source adapter 生命周期契约 | 新 source/integration adapter 需要保留外部事实的稳定 identity、cursor、source metadata、投递幂等和故障归属；现有 adapter 接入若无法证明这些事实则不得扩展。 | `host/sourceadapter`、integration adapter owner；已交付 source-bound metadata/identity、pending receipt CAS、cursor-after-commit、`sent/gone/retryable`、health、dispose/abort、同机单写文件重开、只读 replay 与离线示例；集成证据证明 Observer 不推进 cursor、确认失败重投经 host CAS 不重复 effect。 | 不把 callback EventID、host observation sequence 或 adapter cache 当 durable cursor；不引入全局 source store、平行 terminal owner 或 replay 侧 effect。 | [source-adapter-lifecycle-contract](../openspec/changes/archive/190-source-adapter-lifecycle-contract/) |
| **C / 已归档 191**<br>attention-oriented runtime diagnostics projection | 宿主需要从现有 RuntimeRecorder/diagnostics 中直接找到需要人工决定的恢复、授权、source、effect 或 gate 问题，而不是自行拼接大量原始字段。 | `runtime/diagnostics` owner；已交付只读快照投影、有限 next action/owner/reference、原子校验、稳定排序/去重/限量、严格 replay 与真实 Composer Run/Stream admission 证据；healthy 和自动 retry 不生成待处理项。 | 不建设 Baymax panel、远程控制面、全局 notification service 或新的诊断写入口；RuntimeRecorder 继续是唯一诊断写入路径。 | [attention-oriented-runtime-diagnostics-projection](../openspec/changes/archive/191-attention-oriented-runtime-diagnostics-projection/) |
| **D / 已归档 192**<br>model surface revision 与 bounded context | host resolver 返回材料增长，或宿主需要判断配置、prompt、tool schema 哪个安全版本进入 provider-neutral request projection。 | `context/hostprojection`、`model/conformance` owner；固定有效 UTF-8 role/content/aggregate byte bounds，非法或超限整组拒绝；显式 opt-in 三槽安全 facts 进入 canonical projection、expected/observed drift、offline replay 和 Run/Stream parity。 | 不截断或部分注入；不增加配置、诊断 writer、QueryRuns 字段或 prompt registry；不从角色、tool order、capability、cache control 推断 model surface；不让该证据拥有授权或 effect。 | [model-surface-revision-and-bounded-context-contract](../openspec/changes/archive/192-model-surface-revision-and-bounded-context-contract/) |
| **E / 已归档 193**<br>role-scoped runtime ports 与 owner index | 现有证据索引无法为 resolver material、model surface 和 source adapter 分别定位唯一 owner 及完整验证链。 | `tool/contributioncheck` 与 documentation owner；已交付可校验的 owner → contract → replay → gate → docs 索引，分别登记三个独立语义，并通过阻断式离线 validator 和成对质量门禁验证。 | 没有两个不同 caller 通过同一宽接口越权的复现，不收窄 runtime port；不建立全局 service locator 或从证据推断执行/恢复能力。 | [role-scoped-runtime-ports-and-owner-index](../openspec/changes/archive/193-role-scoped-runtime-ports-and-owner-index/) |
| **F / 已归档 194**<br>child/composer continuation public contract | child/subagent/fanout 的执行 wiring、身份和失败传播已有基础；已补齐 child pause-specific continuation evidence，但支持范围仍受 owner/deployment profile 限制。 | `orchestration/composer` 与 child continuation owner；已交付 source-position checkpoint binding、fresh-process evidence、三类 pause cell、stable cursor/retention floor、expired/gap typed error、重复恢复与已完成 effect 不重跑，并将 capability promotion 绑定到显式 File owner + native history + executor。 | 不把 child 执行能力写成跨机器或多写者恢复能力；不得借用 workflow/team/mailbox history 或重新 Run parent 模拟恢复；任一 owner、history 或 executor 证据缺失时 planner 继续返回 `unsupported_capability`，不得降级 direct。 | [child-composer-continuation-contract](../openspec/changes/archive/194-child-composer-continuation-contract/) |
| **G / 已归档 195**<br>parallel/vote team source-owned checkpoint/restore | team parallel/vote 的并发、成员身份、聚合/投票和失败传播已有基础；已完成恢复摘要绑定完整聚合策略、vote provenance 和部署能力证据。 | `orchestration/teams` owner；已补齐 team policy digest/checkpoint metadata，验证 completed/pending member、投票参与边界、tie-break、duplicate claim、fresh-process restore 与 Run/Stream parity；能力条件明确暴露 same-host 限制。 | 未配置 team source owner/store 时继续 terminal-only/unsupported；不能从 child/workflow 支持推导 team 支持，不能以 mailbox lifecycle 或 history replay 替代 team checkpoint；ambiguous in-flight member 必须 recovery-required/unsupported。 | [team-native-continuation-checkpoint-restore](../openspec/changes/archive/195-team-native-continuation-checkpoint-restore/) |
| **H / 已归档 196**<br>可部署的 source-owned durable history store contract | 现有 native history 能表达 source identity、sequence、opaque cursor、retention floor 与 bounded replay；FileStore/既有证据仍不足以声明跨机器、多写者、多实例生产恢复。 | `core/history`、runner、child、team、workflow、mailbox source owner；已交付显式 owner-store factory/deployment binding、same-host multi-instance CAS/fencing、stable event identity、幂等 append、bounded `ReadAfter`、retention/expired/gap typed errors 与 crash-before-projection replay/reconciliation；source append 与 Danny projection 不做跨项目事务，改以 source identity/cursor + projection idempotency 明确对账语义。 | 不把 callback EventID、application snapshot 或静态 manifest 当 source history；不声称跨机器协调或 source/projection 原子提交；source store 不可用必须 `recovery-required`，不能从头重跑不确定 effect。 | [deployable-source-history-store-contract](../openspec/changes/archive/196-deployable-source-history-store-contract/) |
| **I / 已归档**<br>mailbox Agent pause restore boundary | 现有 `NewContinuationWorker` 的 owner-native handler continuation 已完成三类 pause 的 fresh-process、duplicate、lease/revalidation、terminal-policy 和 completed-effect non-replay 证据。 | `orchestration/mailbox` 继续拥有 message/delivery/lease/attempt/checkpoint/ack/retry/DLQ；显式 FileStore + registered resumer/revalidator 声明 handler safe point，并支持 successor checkpoint lineage。planbridge 只委托既有 worker，不创建 worker/queue/restore loop。 | 仅声明 same-host/single-writer/sequential reopen；不声称跨机器、多写者、多实例 durable restore；默认 `NewWorker`、mailbox history replay、redelivery/lease reclaim 和 planbridge resumed execution 仍 unsupported。 | `2026-11-10-mailbox-agent-pause-restore-boundary` |
| **J / 已归档 197 证据刷新**<br>upstream findings 与当前 Baymax pin 对齐 | upstream finding 仍记录旧 pin，不能把旧版本结论直接作为当前版本正式复现；当前代码/contract evidence pin 为 `v0.0.0-20261103091945-d2e08cd6dc8c`。 | docs/upstream owner；已以当前 pin 固化 child/team/source-history/mailbox/cancellation/retry 的证据矩阵、部署前提和未验证项；旧 pin 仅作为历史背景，不关闭或迁移结论。 | 不因旧 finding 推断当前版本 bug；无真实 endpoint/model/key 时 live-smoke 保持 `skipped-unconfigured`，不写成 Baymax 代码失败或成功。 | [refresh-upstream-findings-current-pin](../openspec/changes/archive/197-refresh-upstream-findings-current-pin/) |
| **K / 已归档 199**<br>主流沙箱执行器后端接入 | 既有 `SandboxExecutor` 接口、`adapter/manifest/sandbox_profile_pack.go` 与 `sandboxconformance` harness 已定义四种后端画像与一致性矩阵，但本仓无生产级执行器实现；宿主需要把 anthropics/sandbox-runtime、open-sandbox.ai、e2b 等主流沙箱运行时作为真实后端接入。 | `adapter`/runtime owner；在契约与 conformance harness 上实现主流沙箱执行器适配（`BuildSandboxExecSpec` → 远端/容器运行时调用）、capability probe 协商、egress 治理对齐，并提供 offline replay 与 adapter onboarding 模板。 | 不在本仓从零自建隔离层；adapter 保持外部 onboarding 模板，不把任意外部运行时默认开启为隔离后端；沿用既有 `sandbox-*-matrix` 验收，不新建平行契约。 | [introduce-mainstream-sandbox-executor-backends](../openspec/changes/archive/199-introduce-mainstream-sandbox-executor-backends/) |
| **L / 已归档 200**<br>Redis 消息桥接跨实例协调 | 当前运行态、Mailbox、实时游标、连接相关性均为进程内存 + 本地文件，`cross_machine` 在契约中被显式定为 unsupported；无消息总线、无 leader 选举、无 session affinity，无法跨 pod 水平扩展。 | runtime/coordination owner；已交付：`core/sourcecoordination.Redis`（SET NX PX 租约 + Lua 原子 CAS + fail-closed scope）、`orchestration/mailbox.RedisStore`（mailboxState 复用 + Redis 状态文档 + 分布式锁）、`core/runner.CursorStore` 接口（memory 默认/redis 注入/内存回落）、`orchestration/instanceregistry`（心跳 TTL、session affinity、`ErrAffinityLost`）、`runtime.coordination.*` 配置域、`scripts/check-redis-coordination-contract.*` gate、`examples/redis-cross-instance` offline 示例；三后端共享契约测试覆盖 fencing/CAS/mailbox 幂等/inflight 回收。 | 无独立分布式锁 + CAS 证据前不声称 `cross_machine` 支持；不新建全局控制面/托管 gateway；运行期 Redis 不可用 fail-closed 不降级；沿用 `durable-source-store-coordination` 的 unsupported 边界，仅扩展已验证的协调后端。 | [redis-message-bridge-cross-instance](../openspec/changes/archive/200-redis-message-bridge-cross-instance/) |
| **M / 已归档 201**<br>持久性与恢复保证矩阵 | 宿主需要从单一入口判断「谁保证身份/检查点/租约/cursor/终态、哪些部署 profile unsupported」，现有规则分散在 host-resume-admission、mailbox、scheduler、history 各 README，跨 owner 对照成本高。 | documentation owner 与 `docs/runtime-harness-architecture.md`；先核对现有 support matrix/capability manifest 的覆盖，再以一个组合场景（Redis coordination + mailbox FileStore + runner native continuation）列出 owner × 保证/不保证 × 部署前提 × 证据路径，只链接既有 contract，不改代码/配置。 | 不新建第二份 contract 权威源；矩阵必须引用 owner README/spec，不复制会漂移的细节；纯文档整理不得提升任何 unsupported 能力。 | `durability-recovery-guarantee-matrix`（文档治理，无行为变更） |
| **N / 已归档 202**<br>长耗时工具恢复的能力协商 | 当前恢复只发生在 runner 安全点；单次长耗时工具（流式、外部 job）没有进度检查点和幂等重入声明，宿主无法判断某个工具是否可恢复。 | `tool`、`core/runner`、`core/checkpoint` owner；先核对既有 pending tool results 与 effect key 语义，再让工具显式声明可恢复 safe point，未声明时 fail closed 返回 typed unsupported；构造执行中进程退出，断言已完成 effect 不重跑且 Run/Stream 一致。 | 不做抢占式恢复任意 Go 代码；不新建第二套工具执行队列或 effect 账本；未声明的能力不得推断为可恢复；不承诺 exactly-once。 | [long-running-tool-resume-capability-negotiation](../openspec/changes/archive/202-long-running-tool-resume-capability-negotiation/) |
| **O / 已归档 203**<br>事件唤醒与 session 自动认领路由 | 已有 source adapter、scheduler claim、mailbox claim 与 instanceregistry affinity，但缺少「外部事件唤醒 parked session → 按 routing key 路由到实例 → 认领」的组合契约，宿主自行拼装容易越权。 | `host/sourceadapter`、`orchestration/instanceregistry`、`orchestration/mailbox` owner；先核对 affinity 与 admission seam，交付 offline 组合示例：事件 → 确定性 routing key（session/thread）→ affinity 查询 → `AdmitHostPlan` 或 runtime input admission；断言唤醒只产生受理，不执行 handler、不 ack、不推进 cursor。 | 不建全局 dispatcher、消息总线或跨租户调度；唤醒不等于执行、ack 或业务提交；无 affinity/fencing 证据时不声明 cross-machine。 | [event-wakeup-session-claim-routing](../openspec/changes/archive/203-event-wakeup-session-claim-routing/) |
| **P / 已归档 204**<br>多 Thread 会话并行语义 | teams/composer 有 parallel/vote，但 session 内仍是单 active Run：steering 单 pending slot、follow-up 串行提升；若宿主需要同一 session 内多 thread 并行推进，现有语义无法表达。 | `core/runner`、`core/types`、`orchestration/teams` owner；已交付：`docs/multi-thread-session-parallel-semantics.md` 冻结 thread = 因果 Run 链、session 单 active Run；列出反向决策在 runtime input、checkpoint key、event cursor、terminal arbiter 的影响清单与负向用例。 | 语义决策完成前不改代码；不引入平行 terminal/decision 语义；不得用 teams 并行能力冒充 session thread 支持。 | [multi-thread-session-parallel-semantics](../openspec/changes/archive/204-multi-thread-session-parallel-semantics/)（仅语义决策，无代码变更） |
| **Q / 已归档 205**<br>有界主动触发与驱动循环 | 已有 source adapter、wakeuprouting planner、`AdmitHostRun` dormant execution、scheduler claim 与 mailbox worker，但没有消费 `AdmissionIntent` 的驱动循环，也没有周期/定时触发原语；宿主若要主动式 personal agent 必须自建外壳。 | `host`、`orchestration/wakeuprouting`、`orchestration/scheduler`、`orchestration/mailbox` owner；先核对 intent 消费点、dormant execution、occurrence 与 worker 自转边界；交付单 session/单 worker 的有界驱动：触发 → wakeup plan → admission → execute，带确定性幂等、预算与 fail-closed。 | 不建全局 dispatcher、消息总线或跨租户调度；不做抢占式执行；只能委托既有 admission/claim owner，不新建平行 task/queue/terminal；无 fencing 证据不声明 cross-machine。 | [bounded-proactive-trigger-loop](../openspec/changes/archive/205-bounded-proactive-trigger-loop/)（宿主侧有界驱动） |
| **R / 已归档 206**<br>出站通知投递端口 | 主动结果没有面向用户的出站 owner：现有最接近的能力只有安全告警异步投递与 A2A callback/channel sink，IM/email/webhook/桌面通知均无实现，主动行为无法形成用户闭环。 | `orchestration/outboxbridge`、`orchestration/scheduler`、host delivery owner；先核对 outboxbridge constructor-only 与 scheduler occurrence/terminal 语义；交付 reference-only outbound descriptor + 宿主实现的最小 `DeliverySink`（webhook 或 IM 至少一种），带重试、幂等、终态与脱敏。 | 不建全局 notification service 或跨租户推送；不把 scheduler terminal 当业务送达；delivery 重试必须与 task 重试、mailbox 重投分离；不承诺 exactly-once。 | [outbound-notification-delivery-port](../openspec/changes/archive/206-outbound-notification-delivery-port/)（宿主侧投递端口） |
| **T / 已归档 210**<br>运行时 hook 生命周期挂点契约 | 现有 `extension/plugin` 的 `HookSpec` 仅声明 Name/Command/TimeoutMS，未声明钩子挂在 Run/Stream 循环的哪个位置；宿主无法以契约方式在工具执行前后、终态前强制介入（借鉴 Claude Code PreToolUse/PostToolUse/Stop 生命周期钩子与 DeepSeek 事件流水线挂点）。 | `extension`、`core/runner` owner；先核对既有 hooks/middleware contract 的覆盖面，定义最小挂点集（tool pre/post、turn 终态前），每类挂点有稳定分类码、超时/失败语义与 Run/Stream 一致性负向用例。 | 不新开平行 hooks/middleware 提案——按「既有范围」以同域增量任务吸收；挂点不得创建第二执行队列、平行终态或诊断写入口；hookproc argv-only 有界子进程边界不变。 | [lifecycle-hook-mount-points](../openspec/changes/archive/210-lifecycle-hook-mount-points/) |
| **U / 已有能力覆盖**<br>终态前确定性宿主验证 | Run/Stream 终态由模型自评产生，宿主缺少「模型宣告完成 ≠ 通过宿主 verifier」的确定性检查接缝（Anthropic harness 实践：agent 会 confidently praise their own work，需以运行时强制代替提示词恳求）。 | `core/runner`、`extension` owner；构造模型宣告完成但宿主验证失败的用例，断言终态被 hold/reject、返回稳定分类且 checkpoint 不被消费；实现可依赖 T 的挂点接缝或独立 opt-in `pre-terminal verification` 入口。 | 不引入平行终止/决策语义；Run/Stream parity 必须保持；验证失败走既有 fail-fast + typed error；verifier 通过不等于业务提交，effect 幂等仍归宿主。 | 已有能力覆盖：`after_reply` lifecycle hook（fail-fast 下 hook error → 终态），无需另立提案 |
| **V / 已归档 209**<br>AGENTS.md 分层指令加载 | `skill/loader` 现仅支持 `agents_md|folder|hybrid` 发现模式加显式 roots，缺少「全局 → 父目录逐级向上 → 当前目录」的就近分层加载语义（借鉴 Claude Code 四作用域与 Pi 三级遍历：越具体的指令越晚进入上下文）。 | `skill/loader`、`runtime/config` owner；先核对 discovery roots 解析现状，交付分层发现/合并顺序契约（含冲突策略与预算上限），验证只有被触发层的技能详情进入上下文。 | 不建立全局 prompt registry；不改变 Run/Stream 语义；分层合并结果仍受既有 skill bundle mapping 与 sandbox allowlist 上界约束；与 memory 的 session/project/global scope 保持职责分离。 | [layered-agents-md-instruction-loading](../openspec/changes/archive/209-layered-agents-md-instruction-loading/) |
| **W / 已归档 208**<br>压缩保留推理与 plan 状态核查 | Codex 以 ARC-AGI-3 证明「保留推理 + 压缩」替代滚动截断可带来约 3 倍得分与 6 倍输出 token 节省；Baymax 的 semantic compaction 切割时 React Plan Notebook 与 reasoning 状态是否作为一等公民保留，尚未有核查结论。 | `context/assembler`、`core/runner` owner；先做核查：构造长任务 compaction 触发用例，断言 plan notebook 状态与关键推理事实在压缩后的可见性；若发现缺口，在既有 context 压缩同域内以增量任务吸收。 | 不新开平行 context 压缩提案（既有范围明文约束）；核查本身不改行为；任何压缩策略调整走既有阈值治理与诊断标注路径。 | [compaction-retained-reasoning-audit](../openspec/changes/archive/208-compaction-retained-reasoning-audit/)（核查类） |
| **X / 已归档 211**<br>模型可见面 provenance 运行时不变量 | 归档 192 已交付模型可见面 revision/digest/length 事实，但「凡进入模型请求的条目都有可校验 provenance 记录」仍是约定，不是运行时断言（借鉴 DeepSeek "Model-visible means logged" 的不变量形式，不引入其原文保留姿态）。 | `context/hostprojection`、`model/conformance` owner；构造缺失 digest/length 事实的投影用例，断言运行时 fail-closed 且分类码稳定；可选交付 opt-in 宿主自持全文重建 profile 供排障场景。 | 默认仍不保留原文；如需扩展诊断/QueryRuns 字段按 additive + nullable + default；digest/length 证据不构成授权或业务提交。 | [model-visible-provenance-invariant](../openspec/changes/archive/211-model-visible-provenance-invariant/) |

这些方向来自对 [deepseek-ai/dsh-superagent-prototype](https://github.com/deepseek-ai/dsh-superagent-prototype) 九章设计文档的架构审阅；它们是 Baymax 可借鉴的 owner、恢复、adapter、诊断和模型可见面治理方向，不表示采用其 DeepSeek Harness 控制面、SQLite application runtime、`danger-full-access` worker 或跨 source 身份 prompt 映射。F–J 是当前 Baymax 能力证据中明确暴露的后续候选：执行 wiring 已存在不等于 continuation restore 已支持，source history 可 replay 不等于生产级恢复，mailbox lifecycle replay 不等于 Agent checkpoint owner。后续候选按同一行动卡格式加入本表：触发信号、owner/入口、最小失败复现、首批实施方向、停止线和 OpenSpec slug 缺一不可。新信号先判断能否作为已有 contract 的增量，不为 DTO/API 已存在或 README 描述单独立项。

M–P 来自对 [Durable Harness 与 Always-on Agent 方案](https://www.shuwu5.cn/article/7431.html)的架构审阅。可借鉴的是三项基础（稳定身份、持久检查点、租约/Fencing）和五项能力（插话、断线重连重放、长耗时工具恢复、事件唤醒认领、多 Thread 并行）的边界划分：插话（steering/follow-up safe point）与重连重放（native history cursor + 只读 replay）已由现有 contract 覆盖，不重复立项；M 只做文档矩阵，N–P 是尚未覆盖的能力缺口。该方案中的托管 Durable 控制面、全局队列/事件总线、跨租户调度和 exactly-once 承诺不适用于本仓边界，不随这些候选引入。

Q–R 来自对「当前仓库作为主动式 personal agent 还缺什么」的评估：引擎侧的持久执行、恢复、唤醒路由和记忆已具备，缺的是宿主侧的有界触发/驱动闭环（Q）与面向用户的出站投递端口（R）。两者都只补宿主外壳的组合层，不改变既有 owner 语义，也不放开全局 dispatcher 或 notification service 的停止线。

T–X 来自对 [前沿 harness 拆解系列（Pi / Claude Code / Codex / DeepSeek Harness）](https://walkinglabs.github.io/learn-harness-engineering/zh/harness-designs/)的架构审阅：T 借鉴 Claude Code 生命周期钩子与 DeepSeek 事件流水线挂点，U 借鉴 Anthropic《Effective harnesses for long-running agents》的「防提前宣告完成」实践，V 借鉴 Claude Code/Pi 的分层指令加载，W 借鉴 Codex ARC-AGI-3 的 retained reasoning 硬数据，X 借鉴 DeepSeek "Model-visible means logged" 的不变量形式（不采纳其原文保留姿态）。该系列中明确不采纳的部分：DeepSeek "Everything is a Plugin" 与「agent 修改自身 harness」同本仓 fail-closed、reference-only、宿主拥有授权与 effect 幂等的边界正面冲突；Pi 会话树任意节点分支/fork 与归档 204 的 thread 语义决策有张力，重开需先修订 204。同域约束：hook 挂点按「既有范围」吸收进 hooks/middleware 同域增量；压缩策略可插拔与「环境上下文只传增量、提示缓存友好」吸收进 context 压缩同域；mid-turn steering（turn/steer）吸收进 realtime 同域，均不新开平行提案。仓库自身治理可直接采纳的一条：AGENTS.md 按「目录页」收缩至硬约束与入口，细节下沉 docs/ 并链接（文档治理任务，不立项，跟踪于 [CONTRIBUTING 文档治理待办](../CONTRIBUTING.md#文档治理待办)）。

### 后续启动顺序与验收重点

下表给出实施顺序和最小验收目标；候选 OpenSpec slug 作为后续立项参考，是否已启动以对应分支的 OpenSpec 查询结果为准。每项满足准入后单独起草、实施、验证和归档，前项完成后再评估下一项；无需为进入下一阶段而扩大当前提案。

| 顺序 | 待实施方向 | 首批可评审交付 | 最小验收重点 |
| --- | --- | --- | --- |
| 已交付 / B | Source adapter 生命周期（归档 190） | source-bound metadata、external identity、cursor 与 `sent/gone/retryable` 契约；health、dispose/abort 边界及离线示例。 | `sent/gone` 确认后才推进 cursor；retryable、取消和持久化前中断保留原 cursor；重复 identity 经 host effect CAS 保持幂等，冲突 identity 拒绝；重开后从已确认位置继续。 |
| 已交付 / C | 面向需处理事项的诊断投影（归档 191） | 从既有 diagnostics 生成只读、有界的 actionable items，包含稳定分类、next action、owner/reference。 | healthy 记录不产生待处理项；unsupported、recovery-required、effect-pending、gate-failed 各有确定归属与行动；不增加诊断 writer 或触发执行。 |
| 3 / D | 模型可见面版本与有界上下文 | resolver material all-or-nothing byte bounds；显式 opt-in configuration/prompt/tool-schema safe facts；canonical request projection、replay、drift 与 provider audit gate。 | 单项与累计超限均整组拒绝且无 partial material；缺省 model surface unavailable；历史 fixture 兼容、未知字段不改变 canonical digest；Run/Stream 一致；外部内容不成为授权依据。 |
| 4 / E | 按角色收窄 runtime port 与 owner 索引 | owner 无法追踪的复现已成立，先维护 owner → contract → replay → gate → docs 索引。 | 已登记语义可定位唯一 owner 和验证证据；port 收窄另需至少两个 caller 证明越权问题，不在本次实施。 |
| 5 / F | child/composer continuation public contract | bounded child checkpoint、fresh-process restore、三类 pause cell、cursor retention/gap、effect 不重跑和 manifest promotion evidence。 | 任一 pause cell 缺新进程证据则保持 child/fanout unsupported，不降级 direct。 |
| 6 / G | parallel/vote team native checkpoint/restore | team/member/aggregate-vote 统一 checkpoint、atomic claim、pending-only restore、vote provenance/tie-break、same-host 条件和 Run/Stream parity。 | 无 team owner/store 或存在 ambiguous in-flight member 时返回 unsupported/recovery-required。 |
| 7 / H | deployable source history store | owner factory 绑定、多写者 CAS/fencing、幂等 event identity、bounded replay、crash reconciliation 和不可用时 recovery-required。 | 未证明跨机器/多实例部署前提时，只声明已验证的同机 profile。 |
| 8 / I | mailbox Agent pause restore boundary | 配置型 handler continuation 的三类 pause、fresh-process restore、successor lineage、terminal/retry/DLQ 投影和 capability/gate 文档。 | 未证明跨机器/多写者/多实例时只保留 same-host profile；不能把 mailbox replay 或 redelivery 当 Agent restore。 |
| 9 / J | current-pin upstream finding refresh | 以当前 Baymax pin 重做正式复现，更新未验证矩阵和 live-smoke 配置前提。 | 旧 pin 仅作历史记录；无真实 provider 配置时保持 skipped-unconfigured。 |
| 进行中 / K | 主流沙箱执行器后端接入 | 主流沙箱运行时的 `SandboxExecutor` 适配、capability probe、egress 对齐与 `sandboxconformance` 离线验收；adapter onboarding 模板。 | 任一外部后端无 capability/fencing 证据则保持 adapter unsupported，不默认开启；复用既有 `sandbox-*-matrix`，不新建平行契约。 |
| 11 / L | Redis 消息桥接跨实例协调 | Redis 实现的 `Coordinator` 分布式锁 + CAS、Mailbox broker、实时游标/连接相关性存储、实例发现与 session affinity；桥接不可用 fail-fast。 | 无独立分布式锁 + CAS 证据前不声称 `cross_machine`；保留同机 File 协调器基线；沿用 unsupported 边界，不扩大声明。 |
| 已交付 / M | 持久性与恢复保证矩阵（文档治理） | owner × 保证/不保证 × 部署前提 × 证据路径的单一对照页，只链接既有 contract，不改行为。 | 矩阵只引用 owner 权威来源；不得成为第二套 contract；不因文档整理提升任何 unsupported 能力。 |
| 已交付 / N | 长耗时工具恢复的能力协商 | 工具声明可恢复 safe point + effect key；未声明 fail closed；恢复不重跑已完成 effect。 | 不抢占式恢复任意 Go 代码；不建第二套执行队列/effect 账本；不承诺 exactly-once。 |
| 已交付 / O | 事件唤醒与 session 自动认领路由 | 事件 → routing key → affinity → admission 的 offline 组合示例；唤醒只做受理。 | 不建全局 dispatcher/消息总线；唤醒不等于执行/ack/业务提交；无 fencing 不声明 cross-machine。 |
| 已交付 / P | 多 Thread 会话并行语义 | 已输出 thread 语义决策：因果 Run 链 + 并行 unsupported；影响清单与负向用例作为重开门槛。 | 语义决策完成前不改代码；不引入平行 terminal/decision 语义；不用 teams 并行冒充 session thread。 |
| 已交付 / Q | 有界主动触发与驱动循环 | 单 session/单 worker 的触发 → wakeup plan → admission → execute 闭环；确定性幂等、预算与 fail-closed。 | 无 `AdmissionIntent` 消费者不再成为宿主私有实现；重复触发不产生重复 Run；亲和/目标缺失 fail-closed；不新建全局 dispatcher/消息总线。 |
| 已交付 / R | 出站通知投递端口 | reference-only outbound descriptor + 宿主实现的 `DeliverySink`（webhook 或 IM 至少一种），含重试、幂等、终态与脱敏。 | 同一 descriptor 重放不重复送达（宿主持有业务幂等）；scheduler terminal 不等于送达；投递失败可重试且有稳定分类；不新建通知服务。 |

## 实施准入与固定边界

1. 先查代码中的 source owner、store、claim/restore seam 和 negative path；不能仅凭类型或 package 存在推断能力。
2. 先提交可重复的正向/负向失败证据；按适用性覆盖 fresh-process/reopen、crash window、duplicate/conflict 和 Run/Stream parity。
3. OpenSpec 的 proposal/design/tasks/spec delta 同步明确部署范围、首批改动、风险、回滚和不建设项；三份主工件均声明 Example Impact Assessment 与 Public Semantic Documentation Commitment。
4. 实施同步更新代码、测试、公开文档、示例和 dedicated gate；全量验证通过后归档、更新本页/索引，再合并并推送。

- source history/checkpoint 由 runner、child、team、workflow 或 mailbox owner 显式注入；Memory 仅 process-local，FileStore 默认仅同机单写、顺序重开。
- history replay 只读，不能触发 Run、Stream、retry、resume、ack、nack、tool 或 model，也不能替代 execution restore。
- continuation 能力按 `execution form × pause reason × owner store` 分别证明；callback EventID、application snapshot 或重新 Run 不构成支持证据。
- 缺少 owner checkpoint、atomic claim、fresh-process evidence 或 source facts 时，返回 typed `unsupported_capability` 或 `recovery-required`；不得伪造恢复。
- Run/Stream 必须保持同一 source terminal 语义，不得引入平行终止或决策路径。

## 既有范围

已归档能力（包括 `extract-common-execution-graph-boundaries` 的 source-neutral topology projection，以及 `coordinate-durable-source-stores-across-writers` 的 same-host multi-instance CAS/fencing）支持矩阵、失败分类、rollback 和证据以 [archive index](../openspec/changes/archive/INDEX.md) 与 package tests 为准。Tracing/eval、context organization、hooks/middleware、realtime、runtime budget、A64 harnessability、diagnostics、state/session snapshot 优先增量回收到现有 contract；不得借此改变 source ownership、恢复边界或质量门禁语义。

以下历史治理锚点由既有 contract gate 校验；完整范围见 [archive index](../openspec/changes/archive/INDEX.md)。

`establish-embedded-host-command-response-and-event-correlation-contract` 保留为 embedded-host 治理引用，不代表新的 active change。

- Tracing+eval 同域增量需求（语义映射、指标汇总、执行治理、回放、门禁）仅允许在本提案内以增量任务吸收，不再新开平行提案。
- Context organization 语义能力同域需求（reference-first、isolate handoff、edit gate、relevance swap-back、lifecycle tiering、task-aware recap）优先在 Context JIT Organization 增量吸收；生产可用治理同域需求（压缩质量门控、冷存检索/清理、一致性回放、强门禁）统一在 a69 吸收，不再新增平行 context 压缩提案。
- Context organization 同域需求（reference-first、isolate handoff、edit gate、relevance swap-back、lifecycle tiering、task-aware recap）优先在本提案内增量吸收，不再新增平行 context 组织提案。
- Hooks/middleware 同域增量需求（lifecycle、middleware、discovery、preprocess、mapping、回放、门禁）仅允许在本提案内以增量任务吸收，不再新开平行提案。
- Realtime 同域增量需求（事件类型扩展、中断恢复语义、顺序/幂等、回放/门禁）仅允许在本提案内以增量任务吸收，不再新增平行 realtime 提案。
- Runtime 预算 admission 同域增量需求（阈值、维度、降级动作、回放、门禁）仅允许在本提案内以增量任务吸收，不再新开平行提案。
- A64 的 harnessability scorecard 只衡量契约、回放、门禁和文档证据；按 harness ROI/depth 分层，坚持 computational-first, inferential-second，并受门禁耗时预算治理约束，不能借此放宽运行时或质量语义。
- State/session snapshot 必须复用现有 checkpoint/snapshot 语义与既有 memory lifecycle，不得重写存储层事实源。

## 长期方向（不进入近期主线）

平台化控制面、跨租户全局调度与控制平面、市场化/托管化 adapter registry 能力、hosted gateway 和远程 event store 不进入近期主线；未来分别以 owner-boundary evidence 单独立项。

## 验证命令

候选起草前运行相关 package 与 reproduction；归档前至少执行：

```bash
go test ./...
go test -race ./...
golangci-lint run --config .golangci.yml
```

```powershell
pwsh -File scripts/check-quality-gate.ps1
pwsh -File scripts/check-docs-consistency.ps1
openspec validate --all
pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1
```
