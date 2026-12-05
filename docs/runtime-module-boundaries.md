# 运行时模块边界

更新时间：2026-11-26

## 执行图拓扑所有权边界

`orchestration/graph` 只拥有有界拓扑规范化、结构校验、确定性拓扑投影与拓扑摘要。它不 import 任何 workflow/team/composer/scheduler/checkpoint executor，也不拥有派发、执行状态、持久化、claim、恢复或终态仲裁。`orchestration/workflow`、`orchestration/teams` 与 `orchestration/composer` 各自只把自己的原生请求转换为这种来源中立形式；workflow 保留任意 DAG 执行，teams 保留策略/聚合语义，composer 的子任务投影仍限定为单次派发。owner 的 plan/checkpoint 摘要与恢复绑定保持权威，并与拓扑摘要相互独立。

## 目标

`host/sourceadapter` 是宿主注入的独立外部投递边界。它只依赖标准库，拥有有界投递 checkpoint 与 pending 身份证据，不扩展 callback Observer 或原生历史所有权。宿主保留 effect CAS、来源信任与调度。不引入 worker、全局 store、执行控制、诊断写入器或运行时配置。文件状态仅为同机单写者顺序重开。参见 [来源适配器生命周期](guides/source-adapter-lifecycle.md)。

明确全局 runtime 平台能力与 MCP 子域能力边界，避免配置与诊断入口继续耦合在单个 MCP runtime 包。

## 宿主恢复准入边界

`RunCheckpointStore` 仍是 metadata-oriented SPI，不代表 continuation state。独立 durable extension 保存 bounded source continuation material 与原 run/session/parent/host/authority/effect correlation，并由同一 source owner 原子 claim/resume。Engine 重启仅在 dependency profile/revision 与 material digest 一致时恢复；host verifier 只做当前准入，不能拼装 source state。FileStore 限定为具备单写锁与原子持久化语义的本机顺序重开，不声称跨机 CAS。direct 三 pause reason 已有 source evidence；composite forms 与 planbridge resumed 仍不开放。continuation capability 的三类 pause reason 按 form 独立投影；source-level pause list、package presence 或 sibling owner 不得提升 cell。mailbox lifecycle continuation 仍不等于 handler execution safe point，因此不得由 planbridge 代建 executor、worker 或 context restore。

`core/types/host_resume_admission.go` 定义 `host_resume_admission.v1` 有界 reference-only verifier 合同，`core/runner.WithHostResumeVerifier` 在原生 dynamic action checkpoint admission 提交前接入。runner 拥有 checkpoint/generation、decision 单次提交、continuation 和事件语义；宿主 callback 拥有可信 plan/revision/authority/tool/write-scope/confirmation/effect 绑定与当前业务授权。`host` 保留通用 command authorization 并委托同一 source guard，不另建 pending registry、执行器或终态 owner。

callback 必须在 source 锁外运行，返回后 source 锁内重检 generation/state/mode/expiry/cancellation/context；拒绝不消费 checkpoint，不发 resolution/terminal。宿主仍在实际 effect 边界 CAS，Baymax 不维护业务账本或分布式 commit。metadata SPI/snapshot/replay 不能恢复新 Engine 内部 request/outcomes；首阶段不扩展 planbridge resumed/team/workflow/mailbox continuation。既有 composer recovery 所有权不因此改动。

无 Provider SDK、业务库或 MCP transport 依赖，无 runtime 配置键或 QueryRuns 新字段；诊断保持 RuntimeRecorder 单写。支持矩阵、重复请求迁移和回滚见 [恢复准入指南](guides/host-resume-admission.md)。callback 锁外执行，source generation/control 在 commit 前重检；业务 CAS 仍属于宿主。

## 宿主 context assembly/handoff 合同边界（归档 165；已交付）

归档 165（`establish-host-context-assembly-handoff-contract`）已在 `context/hostprojection` 实现 `host_context_projection.v1` 的纯 descriptor/admission/resolver API，并在 direct Run/Stream assembly 与 `handoff.v1` correlation 处接线。bridge 的 constructor/API 固定限制为 32 KiB serialized descriptor、64 opaque references、256 UTF-8 bytes/reference 与 128 UTF-8 bytes/digest；校验顺序为 structure/limits、canonical digest、correlation/capability subset，随后才调用宿主 fresh current-authority resolver。direct Run/Stream 仅在既有 Context Assembler 启用时执行该 opt-in admission/resolution；禁用时保持 assembler bypass。宿主仍拥有 role/source-trust/business-reference/tool allowlist、private memory/knowledge、业务 revision/authorization 与 commit gate；`context` 仅在宿主预过滤后请求 transient current material，并复用既有 assembler、`handoff.v1` 和 reference-first restore。correlated restore 返回 material 给 caller-owned injection，不自行注入、resume 或 run。该 contract 不创建 source-body store、Provider SDK dependency、budget ledger 或恢复状态机。

该边界禁止 `context/*` 引入 Provider SDK、source-body store、预算写回、全局 projection registry、直接 RuntimeRecorder 写入或新的 execution/terminal/recovery state machine。descriptor/handoff digest 只能证明规范化事实一致；finite `host_context.*` 分类 fail-closed 且不包含 body/callback error。restore 必须保留既有 source validation，并由宿主用 fresh resolver 重新确认当前 source access；resolver-independent restore 必须拒绝。该 contract 不新增 env/file/hot-update 配置、RuntimeRecorder 或 QueryRuns 字段、host wire command、outbox/mailbox 或动态 action continuation。dedicated replay、shell/PowerShell gate、标准 quality-path wiring、验证记录与离线示例已经交付。范围和回滚见归档 [proposal](../openspec/changes/archive/165-establish-host-context-assembly-handoff-contract/proposal.md)。

当前增量为 resolver material admission：每项非空、有效 UTF-8 的 role/content 分别最多 64 bytes/64 KiB，单次 role+content 合计最多 256 KiB；越界或非法 UTF-8 整组返回 `host_context.limit_exceeded`，不得截断或部分注入。`model/conformance` 的可选 model-surface summary 只承载显式安全且 revision 有效 UTF-8 的 revision/digest/length facts，不跨入 `context/*`，也不新增配置、诊断 writer 或恢复 owner。

resolver 实现 `hostprojection.ProvenanceResolver` 时，assembler 与 correlated restore 在注入前强制每条模型可见 entry 具备 `reference/digest/length` provenance；缺失、结构非法或漂移分别以 `host_context.provenance_missing` / `host_context.provenance_malformed` / `host_context.provenance_mismatch` fail-closed，且不返回部分 material。provenance 记录不保留原文，只证明 identity 一致，不授予授权或业务提交；未实现该接口的 resolver 保持既有 `Resolve` 语义。

## 模块职责

- `runtime/config`
  - 统一配置加载（YAML + env + default）
  - 配置校验与 fail-fast 启动
  - 热更新与原子快照切换
  - MCP profile 解析（作为配置字段的一部分）
- `runtime/diagnostics`
  - 统一诊断数据模型与有界存储
  - `call/run/reload/skill` 记录与查询
  - 配置脱敏输出辅助
- `orchestration/composer`
  - `library-first` 组合入口，统一装配 `runner + workflow + teams + a2a + scheduler`
  - 负责组合层接缝与调度桥接，不吸收 provider 协议逻辑或 transport 内部细节
  - 组合路径摘要仅通过标准事件注入（`run.finished` additive 字段），不直接写 diagnostics store
  - recovery 编排（load/validate/reconcile/resume）仅由 composer 收口；恢复快照与重放结果必须经标准事件进入 RuntimeRecorder 单写路径
- `orchestration/wakeuprouting`
  - 只读 planner：外部事件 → 确定性 session/thread routing key → `instanceregistry` affinity/liveness → `AdmissionIntent`
  - 不注册/绑定实例、不提交 admission、不执行 handler、不 ack、不推进 cursor；无亲和或目标消失 fail-closed，不回退任意实例
  - 只依赖标准库与 `orchestration/instanceregistry`；宿主仍拥有提交、幂等 CAS 与业务提交
- `orchestration/proactivedriver`
  - 宿主侧单 worker 有界组合：trigger → `wakeuprouting` plan → 注入的 admission → 注入的 executor
  - 只拥有进程内幂等 ledger 与窗口预算；不建队列、dispatcher、消息总线、调度、终态、cursor 或 checkpoint 状态机
  - 只依赖标准库与 `orchestration/wakeuprouting`；admission/execution 仍委托宿主既有入口，failed 键不自动重试
- `orchestration/outbounddelivery`
  - reference-only 出站 descriptor + 宿主实现的最小 `DeliverySink`；webhook 参考实现只做有界投递重试与终态分类
  - 每次尝试设置 `Idempotency-Key`；不拥有投递账本或 exactly-once，接收方负责去重与业务提交
  - 只依赖标准库；不新增全局 notification service，scheduler terminal 与 mailbox ack 不等于送达
- `orchestration/invoke`
  - 统一同步远程调用抽象（`submit + wait + normalize`）
  - 负责 A2A 终态收敛、context 优先取消/超时语义、错误分层与 retryable 提示归一
  - 仅提供 orchestration 复用能力，不持有调度状态，也不直接写 diagnostics store
- `orchestration/teams`
  - Teams 协作编排基线（`serial|parallel|vote`）
  - Mixed local/remote worker 执行目标（`target=local|remote`）与统一任务生命周期
  - 角色与任务生命周期语义（`leader|worker|coordinator` + `pending/running/succeeded/failed/skipped/canceled`）
  - 通过标准事件发射 Teams timeline/摘要元数据（含 `team.dispatch_remote/team.collect_remote`，不直接写 diagnostics store）
- `orchestration/workflow`
  - Workflow DSL 基线（`step/depends_on/condition/retry/timeout`）解析与静态 DAG 校验
  - A2A remote step（`kind=a2a`）在现有 adapter 下执行，复用 workflow retry/timeout/checkpoint 语义
  - 确定性调度、重试/超时、checkpoint/resume 执行语义；workflow-first source-owned graph continuation 仅在 manifest evidence 宣称的格子开放
  - 通过标准事件发射 Workflow timeline/摘要元数据（含 `workflow.dispatch_a2a`，不直接写 diagnostics store）
- `a2a`
  - A2A 最小互联能力（`submit/status/result`）与任务生命周期语义
  - Agent Card 能力发现与确定性路由输入（静态注册 + capability 匹配）
  - A2A delivery 模式协商与降级（`callback|sse`）以及版本协商（`strict_major + min_supported_minor`）仅在 `a2a/*` 实现，不下沉到 MCP 传输层
  - 保留并透传组合编排关联字段（`workflow_id/team_id/step_id/task_id/agent_id/peer_id`）
  - 通过标准事件发射 A2A timeline/摘要元数据（不直接写 diagnostics store）
- `adapter/manifest`
  - 外部 adapter manifest 合同解析、字段校验与兼容范围判定（manifest template contract）
  - 激活边界 fail-fast（missing/invalid/compat-mismatch/required-missing）
  - 输出 deterministic 合同错误分类，供 conformance 与 gate 回归复用
- `adapter/capability`
  - requested vs declared capability 协商（capability negotiation contract）
  - 策略收敛：`fail_fast|best_effort` 与 override 语义
  - reason taxonomy 收敛：`adapter.capability.*` 命名空间
- `model/catalog`
  - 库自有的不可变 provider/model 描述符目录，以及脱敏后的
    credential 证据准入评估
  - 复用 `adapter/capability`；不执行 provider 发现、网络探测、
    credential 存储或诊断写入
  - 在 provider 执行前，为一次 Run 或 Stream 冻结规范化 catalog generation 与
    准入事实
  - 拥有有界 `model_catalog_routing_admission.v1` 的归一化/审计，以及
    显式 opt-in 的纯候选解析器；解析器输入由宿主提供，
    绝不成为全局可变路由器
- `model/openai` / `model/anthropic` / `model/gemini`
  - 各自拥有 provider-native tool call/result、thinking、usage、Unicode/empty content 与 stream edge 到 canonical contract 的转换。
  - `model/toolcontract.InterpretRequest` 只提供无 SDK 依赖的 canonical request facts；官方 SDK request builder、system/user/assistant 映射和 native tool-result/function-response part 必须留在对应 provider 包内。
  - Generate、Stream 与 CountTokens 复用相同 canonical facts；SDK 不可表达的 token-count 字段只能记录为明确 capability exception，不得退化成文本信封。
  - capability/request-shape fallback 只能发生在 model step 调用前；首个语义 stream event 是不可跨越的 provider-switch fence。
  - `core/runner` 只消费 canonical values 并拥有 step、terminal 与 Run/Stream parity；禁止抽取新的共享 wire protocol 或把 Provider SDK 引入 `context/*`。
- `context/budgetprojection`
  - 只拥有 `budget_projection.v1` 有界只读派生投影契约与离线预算利用 benchmark。
  - 只依赖标准库：不 import `runtime/*`、`orchestration/*`、`model/*`、`observability/*`，因此不会形成 `context → runtime` 反向依赖，也不构成第二本预算账本。
  - 预算事实仍由 `runtime/config`（ReAct iteration/tool-call limit、`budget_admission.v1` 的 cost/latency 决策）、`orchestration/scheduler`（`ParentRemainingBudget`）与 `core/runner`（React Plan Notebook）各自拥有；投影不写回、不参与终态判定。
- `extension`
  - transport-neutral descriptor、source precedence、digest provenance 与 capability/admission 合同
  - external authoring conformance 仅消费 extension/adapter/policy/sandbox 的 source-owned 投影；不执行不受信任源码、不拥有第二套生命周期或终态状态机
  - 有界的 Hook/tool 执行、turn 快照/保存点、activation 生成/重载/回滚
  - 不直接写 diagnostics；生命周期事件必须经 `observability/event.RuntimeRecorder`
- `extension/plugin`
  - 组合层只做 bundle 清单校验、命名空间与锁文件：公开工具名为 `plugin:<bundle>:<tool>`，传给 `extension` 的描述符 identity 为 `<bundle>-<item>`
  - `plugin.lock.v1` 按 name 稳定排序、临时文件 + rename 原子替换、digest 不一致 fail-closed；锁文件只表达安装/启用，不表达准入或业务提交
  - `extension/plugin/hookproc` 只做 argv-only 子进程传输与有界 I/O，超时/panic/执行失败复用 `extension.Execute` 分类；不解析 shell、不加载 Go plugin/WASM、不提供 marketplace 或签名信任链
  - 每个 hook 必须声明 canonical lifecycle phase（`before_reasoning`/`after_reasoning`/`before_acting`/`after_acting`/`before_reply`/`after_reply`），挂点仅用于宿主接线；本层不调度、不执行 hook
  - 不注册工具、不执行 hook、不写诊断；工具注册与 runtime 接线仍由宿主完成
- `adapter/scaffold`
  - 外部 adapter 脚手架生成与模板收口
  - 生成 manifest/conformance/negotiation baseline 测试骨架
  - 通过 drift gate 维持模板与主线契约一致
- `orchestration/scheduler`
  - 分布式 subagent 调度基线（enqueue/claim/heartbeat/lease_expire/requeue/complete/fail）
  - QoS 治理能力（`scheduler.qos.mode` + fairness 窗口 + retry backoff + DLQ）仅在该模块内实现
  - 维护 task/attempt/lease 状态机与 terminal commit 幂等语义（`task_id+attempt_id`）
  - parent-child guardrail（`max_depth|max_active_children|child_timeout_budget`）fail-fast 拒绝
  - 通过标准事件发射 Scheduler/Subagent timeline（`scheduler.*` / `subagent.*`，不直接写 diagnostics store）
- `orchestration/snapshot`
  - 统一 state/session snapshot manifest 合同（schema/version/segment/digest）
  - 导入策略固定为 `strict|compatible` + `compat_window`，冲突场景 fail-fast
  - operation 级幂等导入语义（duplicate import -> no-op）只在合同层实现
  - 不直接写 diagnostics store；观测仍经标准事件单写路径收口
- `mcp/profile`
  - MCP profile 常量与策略解析（仅 MCP 语义）
- `mcp/retry`
  - MCP 重试控制（retryable 分类 + backoff）
- `mcp/diag`
  - MCP 调用摘要字段模型与本地有界缓存
- `mcp/internal/reliability`
  - MCP 内部共享重试/超时/backoff 执行骨架（internal-only）
- `mcp/internal/observability`
  - MCP 内部共享事件发射与诊断映射桥接（internal-only）
- `mcp/http` / `mcp/stdio`
  - 传输实现
  - 消费 `runtime/config.Manager` 配置与诊断 API
- `core/runner` / `tool/local` / `skill/loader`
  - 消费全局 runtime 配置快照
  - 产出标准运行时事件（不直接写诊断存储）
  - `tool/local` 负责工具调用实际执行；工具生命周期合同仅对其既有 lookup/validation/policy/sandbox/middleware/retry/panic/finalize 边界做 transport-neutral 投影，不拥有第二套 Tool 状态机或 hosted executor
  - dynamic action resume 只保存 opaque action reference、checkpoint metadata 和 idempotency facts；PendingAction 业务正文、授权、确认策略与 executor 仍由 Application/adapter 拥有。该路径与 Realtime resume、retry、follow-up promotion 分离。
- `tool/schemaaudit`
  - 只接收宿主已经准入的 bounded provider-neutral tool snapshot，负责 schema canonical facts、pressure、synthetic quality 与有限策略的离线比较。
  - 不调用 `tool/local`、MCP、Provider SDK/tokenizer，不访问网络/文件/时钟/credential，不修改 registry、allowlist、sandbox、Skill、ModelRequest 或运行时配置；raw schema 只允许在内存 canonicalization 阶段出现。
  - Eval corpus/Badcase 只作为 optional advisory；replay 与 Run/Stream parity 只比较有界 normalized facts，不能形成第二 admission、selector、router 或 terminal 状态机。
- `tool/aci`
  - 提供 provider-neutral 的工具描述模板、统一截断协议与参数保真诊断，版本 `tool_aci_contract.v1`。
  - 纯离线只读：不执行工具、不访问网络/文件/时钟/credential，不写 RuntimeRecorder，不修改 registry、allowlist、sandbox、ModelRequest 或运行时配置。
  - 不替代 `tool/local` 的执行路径与 `tool/surfaceprojection` 的披露投影；截断结果必须携带全量 digest，不能形成第二证据所有者。
- `observability/event`
  - 事件日志与分发
  - `RuntimeRecorder` 作为诊断唯一写入入口，将事件映射为统一诊断记录

## 依赖方向

`core/types.NativeExecutionProjector` 是只依赖标准库的纯验证/快照/协议投影；`host/eventadapter` 只依赖标准库与 `core/types`，同步消费已有 source 的 EventHandler。runner、workflow、teams、scheduler、composer、A2A 继续拥有执行、预算、恢复和 terminal。adapter 不 import 这些 execution owners、Provider SDK 或 diagnostics store，不新建 subscription worker、global ordering/dedup queue、terminal FSM 或 retry/resume 控制。

宿主负责 sink 持久化、授权、task/revision/effect references、业务 commit gate 和 AG-UI/SSE。callback source 选择必须显式，parent/causation facts 原样保留，独立并行 source 使用独立 observer。Realtime 仅经已有 source-normalized binding 的纯 projector；cursor replay 不等于 execution resume。observer failure/Close 只停止观察；RuntimeRecorder 继续是诊断单写入口，无新 QueryRuns 字段和 runtime 配置键。验证：`scripts/check-native-execution-event-contract.sh/.ps1`；详细 [合同](../host/eventadapter/README.md)。

允许方向（简化）：

已交付的 [宿主执行计划桥接](../orchestration/planbridge/README.md) 位于 `orchestration/planbridge`，依赖 core/types 与既有 runner/composer/workflow/teams/scheduler 的原生入口和 validator；允许与独立 `host/eventadapter` 接线，禁止反向让 event adapter 控制执行。它只持有 bounded detached plan/binding facts，先全计划预检再委托一个 source owner；不得增加执行/预算/retry/terminal/recovery 状态机、worker 或诊断写入入口。

宿主仍拥有业务 policy、授权、revision、effect key、input/handler binding 与 commit gate；identity/digest 不是授权。共享 scheduler claim 不提供任意 task-specific dispatch；local child 仅允许隔离独占 binding。mailbox 必须通过 manifest-approved native binding；组合动态暂停和 planbridge resumed 请求按不支持合同先拒绝，direct runner pause 保持原生语义。支持范围、constructor-only bounded limits、错误与回滚见 package/API 文档；source history replay 不增加 execution restore 能力。

`runtime/*` -> (不依赖 `mcp/http` 或 `mcp/stdio`)

`mcp/*`, `core/*`, `tool/*`, `skill/*`, `observability/*`, `orchestration/*`, `adapter/*` -> `runtime/*`

禁止方向：

- `runtime/config` 或 `runtime/diagnostics` 反向依赖 `mcp/http` / `mcp/stdio`
- 非 `mcp/*` 包依赖 `mcp/internal/*`
- Teams 编排直接写 `runtime/diagnostics` 存储（必须经 `observability/event.RuntimeRecorder` 单写入口）
- Workflow 编排直接写 `runtime/diagnostics` 存储（必须经 `observability/event.RuntimeRecorder` 单写入口）
- A2A 模块直接写 `runtime/diagnostics` 存储（必须经 `observability/event.RuntimeRecorder` 单写入口）
- Adapter 契约模块直接写 `runtime/diagnostics` 存储（必须经标准事件/门禁链路收口）
- Extension 不得绕过 `runtime/config` readiness/policy、sandbox/allowlist 或 `RuntimeRecorder` 单写入口
- External authoring conformance 只能离线验证既有 owner；fixture/replay 不得访问网络、写入运行时诊断或修改 workspace/source state
- Scheduler 模块直接写 `runtime/diagnostics` 存储（必须经 `observability/event.RuntimeRecorder` 单写入口）
- Composer 模块直接写 `runtime/diagnostics` 存储（必须经 `observability/event.RuntimeRecorder` 单写入口）
- 将 peer 协作语义下沉到 `mcp/*`（A2A/MCP 职责重叠）
- 在 `adapter/*` 之外重复实现 manifest/capability 合同解析，造成错误分类与回放语义漂移
- `model/catalog` 或 `runtime/*` 进行远程 model discovery、background refresh、credential storage，或持久化 credential material
- provider/model admission 绕过 `adapter/capability`、`runtime/config` readiness aggregation，或 `RuntimeRecorder` 单写入口

CI 通过 `scripts/check-runtime-boundaries.sh` 做静态检查。
治理型评审可结合 `docs/modular-e2e-review-matrix.md` 执行“模块 + 主干链路”双视角核验。

R4 多代理共享契约前置门禁（阻断级）：
- Linux/macOS: `bash scripts/check-multi-agent-shared-contract.sh`
- Windows: `pwsh -File scripts/check-multi-agent-shared-contract.ps1`
- required-check 候选: `multi-agent-shared-contract-gate`
- Scheduler/Subagent 收口要求：reason 必须为 `scheduler.*|subagent.*`，且 scheduler 管理路径需携带 `task_id` / `attempt_id` 关联字段。
- Scheduler QoS 收口要求：`scheduler.qos_claim|scheduler.fairness_yield|scheduler.retry_backoff|scheduler.dead_letter` 必须经 timeline 事件进入 RuntimeRecorder 单写路径。
- Composer 收口要求：`orchestration/composer` 仅做 orchestration glue；scheduler fallback 与子任务摘要信号必须以事件方式进入 RuntimeRecorder 单写路径。
- Recovery 收口要求：`orchestration/composer` 负责恢复状态机与冲突终止语义（`fail_fast`）；恢复 reason（`recovery.restore|recovery.replay|recovery.conflict`）与 run 摘要字段必须走事件单写入口。
- 明确禁止：`orchestration/scheduler` 直接写 `runtime/diagnostics`（必须经 `observability/event.RuntimeRecorder` 单写入口）。

## Owner 建议

[owner 证据索引](owner-evidence-index.md) 只记录已登记的语义 owner 及其离线证据。它既不是运行时注册表，也不是授权决策、恢复能力或业务 effect 的证明。既有 source、执行与诊断 owner 仍保持各自边界。

- `runtime/config`：平台基础设施 owner
- `runtime/diagnostics`：可观测性 owner
- `mcp/profile`、`mcp/retry`、`mcp/diag`：MCP owner
- `skill/loader`：Skill owner

## 扩展约束

## Agent Runtime Protocol 投影边界

`core/types` 中的 Agent Runtime Protocol 对象（Session/Run/Step/Event/Artifact/Checkpoint）只提供面向嵌入宿主的稳定引用和关联字段，不拥有第二套执行状态、存储或传输实现。映射必须单向保留 source module：

- `core/runner` 负责 Run/Stream、模型/工具步骤与终止语义；
- `orchestration/workflow`、`teams`、`scheduler` 分别负责 DAG、协作和 attempt/lease 状态；
- `a2a` 负责 peer Task、Agent Card、delivery/version 协商；
- `core/types` realtime 与 `core/runner` 负责 realtime event、cursor、seq、dedup、interrupt/resume；
- `orchestration/snapshot` 负责 checkpoint manifest、schema、digest、restore policy 和 import idempotency；
- checkpoint history/workspace provenance 仅由 `core/types` 与 `orchestration/snapshot` 做 reference-only projection；snapshot 仍是唯一事实源，workspace/sandbox 仍拥有副作用与 policy，禁止新增第二套 store、workspace filesystem 或 control plane；
- `observability/event.RuntimeRecorder` 继续是 diagnostics 唯一写入入口，protocol 映射只能复用标准事件路径。
- Durable runtime event-stream binding 仅由 `core/types`/`core/runner` 做 transport-neutral source projection；Realtime 保持 cursor/history/sequence/dedup/interrupt-resume 所有权。禁止在 binding 层新增 listener、connection manager、hosted Event/Session service、external event store、global queue 或 control plane。
- Embedded host coordinator (`host`) 仅维护 connection-scoped bounded correlation、pending 收口与 serialized delivery；命令 admission、source control、terminal recovery、event subscription、steering/follow-up admission 和 diagnostics 事实分别委托既有 owner。`host/jsonl` 只负责 strict LF framing，`cmd/host-jsonl` 保持 stdout protocol-only、stderr diagnostics。Host facts 必须经注入的 `types.EventHandler` 进入 `RuntimeRecorder`，不得直接写 `runtime/diagnostics`。只有 source 返回的 durable Realtime projection 同时声明 `drop_with_record` 与 source outcome 时，`delta` 才可按有界队列压力丢弃并记录；direct Runner callback、非 `delta` 事件或无标准 EventSink 时一律 non-droppable。Steering 只在 `core/runner` 的既有 safe point 应用，follow-up 只通过既有 Run/Stream admission path 晋升；Host 不拥有输入队列、Session history、terminal state 或 Realtime cursor。不引入新 runtime 配置、hosted listener、global queue 或平行生命周期状态机。
- Event-stream terminal recovery 仅组合 source-owned binding、terminal outcome 与 retained facts 投影；observer disconnect/stop 不得改变 Run lifecycle 或触发 retry/resume。terminal conflict 必须经既有 arbiter 记录，禁止新增第二套 terminal state machine、binding queue、history store 或恢复 worker。
- `ProtocolDescriptor`、bounded Session context 与 same-Session admission outcome 是 opt-in、side-effect-free projection；Runner、Composer/Workflow、Teams、Scheduler、A2A、Realtime 继续拥有授权、队列、锁、分支、取消与持久化事实。
- capability negotiation 复用 adapter 的 required/optional、`fail_fast|best_effort` 与 reason taxonomy；descriptor 的 action availability 不等于 authorization。

该投影不得引入 hosted REST/SSE 网关、session/artifact store、Redis Stream 或其他平台控制面依赖；也不得把 A2A、MCP、Realtime、Snapshot 的 source-of-truth 语义改写为平行协议。

- 新增全局配置字段时，必须同步：
  - `runtime/config` schema + validation
  - `docs/runtime-config-diagnostics.md` 字段索引
- 新增诊断记录类型时，必须同步：
  - `runtime/diagnostics` record 定义
  - 文档中的字段与语义说明

## 全局限制（职责分工重点）

- Context Assembler 与 Model Provider 的职责必须分离：
  - `context/assembler` 只做策略编排与触发时机控制（例如 CA3 压力分区、阈值判定、计数调用节流）。
  - `model/*` 负责 provider 协议细节与官方 SDK 调用（包括 token count、能力探测、流式映射）。
- 禁止在 `context/*` 中直接引入 provider 官方 SDK（OpenAI/Anthropic/Gemini），避免跨层耦合与升级扩散。
- `context/handoff` 只定义有界交接 DTO、验证和恢复投影，不拥有或复制 Session History、Checkpoint、Snapshot、Artifact 正文。
- 任何新增 provider 级能力（例如 token count、模型元数据查询）应先落在 `model/<provider>`，再由上层通过接口复用。
- Provider 与 model 目录是由宿主注入的有界元数据，不是 provider SDK
  客户端。Provider 协议与 token 计量细节仍留在
  `model/<provider>`；`context/*` 仍然禁止 import provider SDK。
## 会话历史与回放边界

## 动作能力证据审计边界

`tool/diagnosticsreplay/action_capability_audit.go` 是宿主已准入的有界 Action 能力快照的只读、离线消费者。Action Gate/参数规则拥有授权与审批；`tool/local` 生命周期 owner 保留派发、重试、尝试与终结事实；Policy/Sandbox 拥有安全决策；action timeline 拥有时序；`observability/event.RuntimeRecorder` 仍是唯一的诊断写入者。该审计不拥有执行、重试、补偿、终态或持久化 Action 状态。

`action_capability_audit.v1` fixture 使用 reference-only 身份、version/digest、scope、attempt/correlation、stage/status 与有界摘要字段。它排除 Tool/MCP/Provider 调用、网络、registry、文件系统、credential、时钟、payload 正文、reasoning、完整命令输出与无界响应。它不引入运行时配置、hosted 执行/session store、全局队列、动态 registry/下载路径、直接诊断写入器或第二套终态状态机。回滚只需移除该离线审计适配器、fixture 与门禁；既有 Run/Stream 与 source-owner 语义保持不变。

## 能力资产来源与发布回滚审计边界

`tool/diagnosticsreplay/capability_asset_provenance.go` 是宿主自有的 Skill、extension、adapter、memory、context 与评估元数据的有界、只读、离线消费者。它归一化稳定身份、version/digest、owner、scope、依赖、消费者、撤回影响与替代兼容性引用；它不激活、撤回、发布或回滚资产。既有 owner 模块仍对生命周期与策略决策保持权威。

`capability_asset_provenance.v1` 投影排除原始 prompt/transcript/reasoning、credential、工作区内容、provider SDK 调用、网络访问、动态 registry、marketplace 解析、hosted 持久化与直接 `RuntimeRecorder` 写入。Replay 与 Run/Stream 对等只比较有界规范化事实。回滚移除该投影适配器、fixture、replay 入口、文档与门禁，无需持久化迁移或运行时行为变更。

会话消息历史仍由嵌入宿主/会话适配器 source 拥有。`core/types` 提供有界引用校验；`orchestration/snapshot` 在 source 拥有的恢复之前校验历史/checkpoint 上下文；`tool/diagnosticsreplay` 执行离线只读归一化。任何运行时包都不引入会话数据库、hosted 网关、provider SDK 依赖、artifact 内容服务或第二套状态事实源。

## 持久化任务/尝试工作区与完成边界

`orchestration/scheduler` 仍是 task、attempt、lease、retry/rollover、stale-attempt 与 terminal-commit 状态的 owner。`WorkspaceProvenance` 是 additive、nullable、reference-only 的关联；scheduler 只校验关联，绝不解析或变更工作区内容。`orchestration/mailbox` 拥有持久化完成投递，而 `core/runner` 在其既有 runtime-input safe point 拥有完成引用准入与应用。不允许引入完成队列或平行的终态/协调状态机。

`orchestration/snapshot` 与 `orchestration/composer` 在既有 `strict|compatible` 与 `compat_window` 规则下执行变更前的关联/完整性对齐。Replay（`tool/diagnosticsreplay`）离线且无副作用。新增引用/分类有界且保护隐私：工作区路径/内容、Git 元数据、完成正文、reasoning、credential 与无界 payload 均从快照、诊断与 OTel 中排除。诊断仍只经 `observability/event.RuntimeRecorder`。

该边界不引入运行时配置键或热更新语义；既有 scheduler/mailbox/recovery/snapshot/runtime-input 配置仍保持 `env > file > default`。回滚移除 additive 引用、fixture 与门禁，无需迁移；既有 scheduler、mailbox、snapshot 与 Run/Stream 行为仍然有效。Git/worktree 管理器、工作区存储、hosted artifact 服务、运行时 Git/shell 执行、自动 merge/push 以及平行 task/session 状态机仍为明确非目标。

Team continuation 状态仍由 `orchestration/teams` 拥有；mailbox host-plan
延续状态仍由 `orchestration/mailbox` 拥有。`planbridge` 可以
校验能力证据并委托给这些 owner，但不能创建
第二套队列、scheduler、journal、worker、重试循环或 checkpoint store。
仅当匹配的 owner 命名空间、
部署范围与证据引用齐备时才宣告组合恢复。

## Redis 跨实例协调边界

`core/sourcecoordination` 拥有 source-owner fencing/CAS 合同及其
Redis 后端；`orchestration/mailbox` 拥有消息投递及其 Redis
后端；`orchestration/instanceregistry` 拥有实例心跳 TTL 与
session→instance 亲和性；`core/runner` 只消费 `CursorStore`
接口，绝不直接 import Redis。`runtime/config` 是唯一
开关来源（`runtime.coordination.*`）；`env > file > default` 优先级与
fail-fast 热更新回滚保持不变。

依赖规则：Redis 客户端由外部注入（不允许包级单例
连接池）；`orchestration/instanceregistry` 不得 import mailbox 或 runner
内部实现；mailbox RedisStore 复用共享的 `mailboxState` 状态机
而不是第二套状态机；任何组件都不得宣称 `cross_machine`
部署范围，除非其后端自证（ping + key 可读）并
回退为不支持。registry 只存亲和性事实——
路由/转发仍属于宿主，本仓库不允许任何 HTTP/LB/控制面
逻辑。回滚 Redis 接线即可恢复 memory/file 形态，无需数据迁移。
# 宿主执行计划桥接边界

`orchestration/planbridge` 可以校验有界 descriptor，并向 runner、teams、workflow 或私有本地 composer/scheduler owner 精确委托一次。它不得获取共享队列、创建 worker、拥有 retry/budget/terminal/recovery 状态、写 `RuntimeRecorder` 或 import MCP 传输。`tool/diagnosticsreplay` 只消费有界 reference fixture，绝不接收可执行绑定引用。

## 应用 outbox 分发桥接（归档 166）

`establish-application-outbox-mailbox-recovery-contract` 已交付 constructor-only 的 `application_outbox_dispatch.v1` bridge；`orchestration/outboxbridge` 接收受限的 reference-only descriptor，并且仅委托一个既有 target：`orchestration/mailbox` 继续拥有 publish/claim/ack/nack/requeue/delay/lease/DLQ，`orchestration/scheduler` 继续拥有 task/attempt/lease/retry/terminal/DLQ。bridge 不拥有 application outbox、业务 effect、cron/DST、业务授权、worker、lease、retry、terminal reducer、分布式事务或 diagnostics state。

宿主保留 outbox confirmation 和 effect idempotency/CAS；dispatch accepted、target lifecycle、host effect evidence 与 host outbox confirmation 是独立事实。mailbox ack、scheduler 或 Run/Stream terminal、descriptor digest 和离线 replay 均不能推断业务提交。恢复保持 at-least-once，并分离 mailbox delivery retry、scheduler execution retry 与 host business-commit retry；如需诊断投影，仍只可经 `observability/event.RuntimeRecorder` 单写。停止构造该 bridge 即为回滚：保留 outbox/message/task/attempt/effect 事实，由宿主以幂等键对账。
### 宿主能力清单与 mailbox 计划桥接

`orchestration/planbridge` 可以读取有界能力清单，并把
清单批准的 `mailbox_async` 绑定委托给 `orchestration/mailbox`。它不得
创建队列、worker 循环、scheduler、lease/retry/DLQ owner、事件 journal 或
终态 reducer。Mailbox 拥有消息/投递/lease/attempt 生命周期；宿主
拥有授权、写入范围、effect 命名空间与业务提交。能力
清单证据绝不替代当前准入。Spec 2 的历史/cursor
replay 委托给具体的 mailbox 来源读取器；Spec 3 的持久化
checkpoint 恢复只在 direct runner source 中实现。独立
配置的 `mailbox.NewContinuationWorker` 是唯一的 mailbox handler 恢复
owner：它封存 effect 前暂停引用，注册的 resumer 随后在重新授权后
继续同一条消息/投递/lease/attempt。该
bridge 只能在该 owner 绑定路径具备精确清单证据后委托；
它绝不创建 handler、worker、lease、retry 或 context 注入路径。
resumer 暂停会写入带 generation 与 predecessor
血缘的后继 checkpoint，且不重跑已完成的 effect。支持的部署为
同机单写者顺序重开；仅生命周期 worker、历史
replay、跨机/多写者 store 与 planbridge resumed 执行
仍不受支持。

### 原生历史来源所有权

`core/types` 拥有有界来源中立历史 DTO、类型化错误与
`NativeEventHistoryReader` 接口，不依赖存储或执行。
既有 `orchestration/mailbox` 状态/后端拥有第一份 journal：
单调的来源本地序列、有界引用事实、基于计数的保留、
floor 与 cursor 范围。FileStore 与其既有
snapshot 一起原子持久化；MemoryStore 只声明进程内可用性。不引入额外
队列、scheduler、worker、journal 服务或生命周期 owner。

`ReadAfter` 只对已保留状态做快照；它不能变更投递、Flush
store、回收 lease、publish、retry、ack、resume/restore、调用 model/tool 或
写 `RuntimeRecorder`。`host/eventadapter` 仍是实时 callback
投影器，不拥有 journal/cursor。`orchestration/planbridge` 可以
把匹配的具体 source 能力投影进清单，包括
source 身份与保留/cursor 事实；其派发路径不读取或
维护历史。`core/history` 提供来源中立的有界原语；
runner/child/team/workflow owner 可以显式注入它，而其默认
路径仍返回不支持，绝不发明 callback 或跨来源
排序。`tool/diagnosticsreplay`
校验 reference-only fixture，不构造 mailbox owner 或任何
执行依赖。历史 replay 不恢复执行，也不证明
业务提交。
## 子任务延续所有权

Composer 可以接受注入的子任务延续 store 与 source owner，但
不创建第二套 scheduler、mailbox 或 replay 循环。Scheduler 仍是
task/attempt/lease/terminal 的 owner；diagnostics replay 仍为只读。

## 持久化存储部署所有权

`core/history.ProjectionLedger` 是可选的 source-owner 提交/证据
扩展，不是第二份执行 journal。它在同一本地
所有权边界内存储来源事件身份、digest、终态证据与
不透明投影确认。历史 replay 可以在消费者崩溃后恢复已提交的
来源事实，但不能证明与 Danny 业务数据库的原子性，
也不能授权 retry/resume。若 ledger 提交
不确定，owner 返回 `ErrProjectionRecoveryRequired`，并保持
source effect fail-closed。

`core/types` 定义分离的部署词汇；每个 source owner
投影自己的 owner 命名空间、写入者 fence 与事务范围。FileStore
与 source journal 默认仍为同机、单写者、顺序重开。owner 可以
显式注入 `core/sourcecoordination.File` 以获得同机
多实例 CAS 与 fencing；这不会增加跨机
保证。`core/checkpoint`、`core/history`、
`orchestration/composer`、`orchestration/workflow` 与 `orchestration/mailbox`
必须拒绝外来或过期写入者，绝不因一次成功
重开就推断分布式保证。`planbridge` 只校验并委托这些
事实；它不创建 fence、协调器、队列或统一 store。

`Journal.ReconcileProjection` 是该边界内唯一的来源历史恢复
接缝。它接受该 journal 已保留的分离事实，并且
只写入显式绑定的匹配 `ProjectionLedger`；它返回
显式的重复结果，并在变更前拒绝外来、冲突、过期或缺口
事实。这是投影证据修复，不是执行恢复，
也不替代宿主的业务事务。

## 关注度投影边界

`runtime/diagnostics.ProjectAttention` 是对调用方提供的
RunRecord 与 reference-only owner 证据的纯读模型。它不依赖
store/writer/执行，也不能决定授权、确认 effect 或推进 source
进度。RuntimeRecorder 仍是诊断单写入口；source/effect
事实仍归各自宿主 owner。参见
[关注度诊断](guides/attention-diagnostics.md)。
