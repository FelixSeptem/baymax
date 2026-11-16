# 执行模型

本页为外部集成方提供一套理解 Baymax 的统一心智模型。它说明运行时使用的
各类名词之间如何关联，以及每个决策由哪个 owner 负责做出。本页有意定位为
语义指南，不替代 `core/types` 中的类型化契约、各包测试或 `openspec/specs`。

## 心智模型

```text
宿主请求
    |
    v
准入与能力检查
    |
    v
逻辑 Run / 执行图
    |
    +--> Task 或 workflow 步骤
    |       |
    |       +--> Attempt（模型/工具/投递执行）
    |                  |
    |                  +--> source 事件事实
    |                  +--> owner 安全点上的 checkpoint
    |
    +--> source 终态结果
                |
                v
       宿主授权与业务 effect 提交
```

关键边界在最下方：Baymax 的 source 可以完成它自身的执行，但只有宿主才能授权并
提交业务 effect。观察到一条事件、确认一条 mailbox 消息，或收到终态 `RunResult`，
都不跨越该边界。

## 核心名词与 owner

| 名词 | 含义 | 主要 owner | 它不能证明什么 |
| --- | --- | --- | --- |
| Run | 由 source/run 身份标识的一次逻辑执行。Run 与 Stream 使用相同的决策与终态语义。 | runner 或某个编排 source | 它本身不是业务事务，也不是持久的恢复句柄。 |
| Session | 可选、由调用方维护的关联范围，用于关联 run 与宿主引用。 | 宿主及相应 source | 它不授予权限，不定义全局事件顺序，也不使 run 可恢复。 |
| Task | 由 scheduler、child、team 或 workflow 编排拥有的单元。 | 该编排 owner | 它不能与 runner 的 Run 或 mailbox 消息互换。 |
| Attempt | 针对某个 task 或消息的一次执行、投递、租约或重试尝试。 | 该 source owner | 重试不是隐形续跑；它有独立的 attempt/因果证据。 |
| Event | 一条 source 事实，或某条 source 事实的有界投影。 | source owner；观察者只做投影 | 回调 EventID 或宿主序号并不自动构成持久游标。 |
| Checkpoint | 安全暂停边界上由 source 拥有的续跑材料。 | 原始执行 owner | 元数据快照、replay 页面或复用的 RunID 都不是恢复材料。 |
| Terminal outcome | 权威的 source 结果，例如 succeeded、failed、canceled、expired 或 dead-lettered。 | source owner | 它不表示宿主业务 effect 已提交。 |
| Business effect | 改变宿主状态的对外写入或领域决策。 | 宿主授权/effect/提交 owner | 它不由 Baymax 诊断、replay、ack、digest 或终态投影拥有。 |

不存在通用的跨 source 序列。runner、child、team、workflow 与 mailbox 可以各自暴露
source 局部顺序，但并行 child 与 team 成员不能被呈现为一条自然有序的事件流。

## 一次请求穿过系统

1. **宿主选择操作。** 宿主提供请求、权限、provider/tool 选择、策略、写入范围和
   任意宿主引用。Baymax 不会探测 provider、不会从 DTO 推断授权，也不会创建隐藏
   的全局 registry。
2. **准入校验能力与身份。** 不支持、不可用、过期、越权、格式错误或已失效的输入
   在执行副作用之前失败。plan digest 或 capability manifest 只证明描述符一致性，
   不构成授权授予。
3. **source owner 执行。** runner 执行模型/工具步骤。编排 owner 执行图、task、
   租约、重试或 mailbox 工作。每次 attempt 与状态迁移都保留其 source 身份与因果链。
4. **观察者投影事实。** `RuntimeRecorder` 是诊断写入入口。原生事件 adapter 是
   opt-in 的回调投影。source history 读取器有界且只读；replay 不能调用模型、工具，
   也不能执行 retry、resume、ack、nack 或业务提交。
5. **source 发布终态证据。** Run/Stream、mailbox、workflow、scheduler 与 team 的
   终态保持 source 专属语义。宿主代码必须评估 source 结果，而不是从观察者状态或
   不完整的事件页重建结果。
6. **宿主决定 effect。** 宿主重新检查当前授权、revision 与幂等/effect key，然后
   提交或拒绝业务 effect。source 终态可以被保留，同时其业务提交仍处于待定或被拒绝
   状态。

## 暂停、重试、回放与恢复

这些操作回答不同的问题：

| 操作 | 回答的问题 | 副作用 | 身份规则 |
| --- | --- | --- | --- |
| Pause | source 在何处安全停止？ | 安全点之后无副作用 | 保留 source run/graph 与待处理动作。 |
| Retry | 应再次尝试哪个 attempt？ | 启动新的 source attempt | 记录重试因果关系；不得把它伪装成原 attempt。 |
| History replay | 该游标之后存在哪些已保留事实？ | 只读 | 只使用 source 的不透明游标与保留规则。 |
| Continuation restore | 原图如何继续？ | source 执行恢复 | 原子地声明原 checkpoint；不得启动新的父级。 |
| Business retry | 宿主 effect 是否应再次尝试？ | 宿主拥有的 effect | 使用宿主的幂等/CAS 规则；不得复用 source ack 作为证据。 |

`input_required`、`approval_required` 与 `budget_exhausted` 是能力单元，而不是通用
行为。只有当对应 source owner 能持久化真实的待处理状态、已消耗预算/截止时间、
已完成结果、终态仲裁与恢复证据时，该形态才算受支持。否则准入必须返回类型化的
`unsupported_capability` 或不可用结果。

## 如何使用该模型

集成新能力时，按顺序回答以下问题：

1. 哪一方 source 拥有该事实与终态结果？
2. 请求的操作属于执行、观察、history replay、continuation restore，还是宿主业务
   提交？
3. 哪个身份必须保持稳定，哪个 attempt/因果身份必须前进？
4. 保留期、游标、checkpoint、租约或过期边界是什么？
5. 哪一个 capability manifest 单元与 contract/replay 门禁可以证明其受支持？
6. 当 source 不可用或不受支持时，宿主应做什么？

先阅读[架构总览](overview.md)，再阅读[运行生命周期](runtime-lifecycle.md)、
[数据与事件流](data-event-flow.md)和[集成能力矩阵](../guides/integration.md)。
字段级规则请沿[文档 ownership 映射](../documentation-ownership.md)中的 source 链接
继续阅读。

## 非目标

本页不定义全局 workflow 引擎、远程控制面、exactly-once 保证或新的持久化层。它不会
把纯终态形态变为可恢复，不会把回调事件变为持久历史，也不会把授权与业务 effect 移入
Baymax。
