# 最佳实践

先读[设计原则](../architecture/design-principles.md)和[运行生命周期](../architecture/runtime-lifecycle.md)。本页给出接入时的操作建议；能力是否真的 supported 仍以 source owner、manifest 和[集成能力矩阵](integration.md)为准。

## durable continuation 边界

只有在显式配置了 source store 且 dependency profile/revision 匹配时才启用 durable continuation。direct runner 持久化 source-owned 状态，并在宿主重新校验和原子 claim 之后由新 Engine 恢复。应把 store 当作执行数据保护：有界 continuation material 包含 normalized request 与已完成的 tool outcome。metadata、event-history cursor、callback replay 或重新运行 parent 都不是替代方案。已 claim 但没有 terminal/successor evidence 的 attempt 属于 recovery-required，不构成重试许可。workflow 与 child/fanout continuation 使用各自 source-owned 的 store 与 evidence；在各自 owner 提供等价的 graph restore material 之前，team、mailbox 与 planbridge 的 resumed 执行仍不受支持。

## Host capability 与 mailbox plan bridge

调用 `orchestration/planbridge` 前先读取 versioned capability manifest；不要
用 package/DTO 存在性猜测 `mailbox_async`、history、checkpoint 或 pause 支持。
只有 manifest、mailbox contract version、当前 source availability 与完整
`HostPlanBinding` 都通过时，planbridge 才会调用既有 mailbox owner。

Mailbox message/delivery/lease/attempt/ack/nack/retry/DLQ 和 source terminal
由 mailbox owner 保持；plan digest、ack 或 DLQ 不是业务 authorization、effect
commit 或 durable resume。重复 dispatch 必须携带同一 authority、occurrence、
parent/causation、write scope 与 effect namespace；冲突 identity 应在 publish 前
fail closed。lease loss 不得通过重新 Run parent 恢复。

- 明确声明 Provider、model、tool、MCP endpoint 和 policy，不依赖自动发现。
- 把宿主 credential、超时、重试、限流和持久化策略留在宿主层。
- 对 Run 和 Stream 编写同一组业务终态断言。
- 使用结构化 tool schema 和 bounded 输入，避免把任意文本当作控制面。
- 诊断先脱敏再导出；fixture 不访问网络、不携带 secret。
- 配置变更先在文件或 fixture 中验证，再启用热更新；失败必须原子回滚。
- 新能力先写 OpenSpec、测试和文档影响评估，再改实现。
- 组件页面引用事实源和验证命令，避免 README 复制完整 contract。

不建议：隐式全局 registry、跨层导入 Provider SDK、旁路写诊断、为了通过门禁而放宽断言。

执行记录应消费真实 `types.EventHandler` 回调，用 [host/eventadapter](../../host/eventadapter/README.md) 显式绑定 source 和已授权 sink。不要把 RunResult 包装成额外 parent/terminal 事件；`input_required` 只表示暂停，未收到终态应记录 incomplete observation。业务 authorization、revision、effect key、receipt identity 和 commit gate 由宿主拥有。

直接事件的 EventID/TraceID 是 mapping reference，不是去重键；两条同 ID 回调都必须保留。并行 source 用独立 observer，不按时间戳生成全局 sequence。不合作 sink 会阻塞 source 回调；应响应独立 observer context 的 deadline，避免无界背压。sink error/timeout 可能发生在写入之后，必须作为 unconfirmed 处理，不能自动 retry。

快照接受有界 JSON-compatible 数据和标准 `time.Time`，拒绝自定义 JSON/Text marshaler。新增公开语义（包括 additive/opt-in）须同步其维护文档、spec、正负测试和门禁；运行 [专用 contract gate](../../scripts/check-native-execution-event-contract.ps1) 和离线示例后再交付。
## retained history 消费方

需要 crash 后补投影时，先查询具体 source 的 `NativeEventHistoryReader.Capabilities` 并核验 `Supported/Durable`、namespace、sequence scope、retention/floor 与 cursor version，再读已确认 cursor 之后的页。FileStore 支持同一 snapshot 的同机单写顺序重开；MemoryStore 只保留进程内事实。runner/child/team/workflow 只有显式注入对应 owner journal 后才 supported；默认 execution path 与 callback observer 的存在不改变这一点。

只在 host 投影确认后持久化 `NextCursor`；crash 前未确认的页可按 source-owned `History.EventID` 重读并做幂等投影。callback EventID/TraceID 仍只是 mapping reference，不能用作此键。不要按 timestamp 合并并行 source 的顺序。floor 是 last removed after-position；`nil` cursor 只读当前保留窗口，不能被记录成完整历史。处理 `ErrCursorExpired/ErrHistoryGap` 时保留已确认 cursor 和返回的 floor evidence，显式报告缺口；不要自动 latest/floor fallback，不要 retry/resume/重新 Run parent。

history read 不能触发 delivery reclaim、业务写入或 diagnostics writer。page `Complete` 只表示本次已读至 retained tail；terminal 需要 source lifecycle evidence，mailbox ack/DLQ 不证明 effect committed。FileStore pending batch/失败持久化时 fail closed；由既有 owner 显式完成持久化，读取不会替宿主 Flush。验证与 [离线示例](../../examples/native-execution-events/README.md) 见 [contract index](../mainline-contract-test-index.md)；停止读取即可回滚，保留 source snapshot/cursor 以便对账。

# 宿主计划桥接边界

把 `host_execution_plan.v1` 视为 opt-in 的编译期一致性 contract：在 activation 时始终于 `Binding.Admit` 中重新评估 authorization、lease 与剩余预算。不要把 digest 当作授权、把 native terminal 结果当作业务 commit，或把离线 replay 当作 Run resume。把 callback/service 保留在受信 binding 中；其实现无法通过 descriptor hash 认证。回滚方式是停止 bridge 调用并改用原生 owner API；保留 task/checkpoint/outbox 事实，并通过宿主 commit gate 对账 effect。

## Application outbox recovery（归档 166）

`establish-application-outbox-mailbox-recovery-contract` 已交付 bridge。接入时，应把 application outbox、业务 authorization、effect key/idempotency/CAS、cron/DST/misfire/backfill 和最终 outbox confirmation 保留给宿主；Baymax 仅复用既有 mailbox 或 scheduler owner。务必把 delivery acceptance、target lifecycle、host effect committed、outbox confirmed 分开记录和判断：mailbox ack、scheduler terminal、Run/Stream terminal、digest 或 replay 都不代表 business commit。

将完整 normalized identity（profile/version、target、outbox/occurrence、revision/effect reference、target binding、source correlation、idempotency key）用于 duplicate 判断；exact duplicate 才能收敛，改变 target/revision/effect binding 的 key reuse 必须拒绝。恢复采用 at-least-once，且不得把 mailbox delivery retry、scheduler execution retry 和 host business-commit retry 叠加。回滚停止新 bridge dispatch、保留事实并由宿主以 effect CAS 对账；不要删除 pending record 或宣称撤销已提交 effect。
