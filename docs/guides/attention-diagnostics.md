# Attention 诊断投影

Owner：`runtime/diagnostics` 维护者。`ProjectAttention` 是针对调用方选定的一页 `RunRecord` 值（通常来自 `QueryRuns`）的纯读模型。
它不查询、不订阅、不写入、不恢复、不重试，也不确认任何内容。
RuntimeRecorder 仍是唯一的诊断写入方。QueryRuns 的过滤、排序、游标与分页默认值均保持不变。

传入 `AttentionRequest{Runs, Evidence, Limit}`。每个输入列表上限为 200 条；Limit 为零表示 50，显式指定的 Limit 必须为 1..200。
RunID 在 Runs 内必须唯一。ID/引用为 1..256 个 ASCII 字节，只能使用
字母、数字、点、下划线、冒号、斜杠、at 符号或连字符。它们必须是不透明的非秘密引用；绝不要包含原始文本、token、包含私有内容的路径、工具参数或凭据。非法输入返回
`ErrAttentionInput`，不返回部分结果，也不回显原始输入。

| 证据 | 代码 | 下一步动作 | Owner |
| --- | --- | --- | --- |
| ProtocolCapabilityReason 恰为 protocol.capability.missing_required，或 ProviderCapabilityOutcome 恰为 blocked | unsupported | inspect_capability | runtime/capability |
| RecoveryConflict 或 StreamRecoveryTerminalConflictRecorded | recovery-required | inspect_recovery | runtime/recovery |
| GateDeniedCount > 0 或 GateTimeoutCount > 0 | gate-failed | inspect_gate | runtime/gate |
| 显式的宿主授权证据 | authorization-required | revalidate_authorization | host/authorization |
| 显式的 source owner 证据 | source-required | inspect_source | host/source |
| 显式的宿主 effect 证据 | effect-pending | reconcile_effect | host/effect |

由 Run 派生的事项引用 RunID。补充的 `AttentionEvidence` 只接受最后三个代码，并携带 RunID 与 Reference；其 owner/action 由代码固定，调用方不能自行提供。RunID 可以指向所选页之外的 run。调用方必须从相关 owner 获取该证据。
该投影既不认证调用方，也不替代一次全新的 owner 读取。
不要根据终态、回调确认、自动重试、缺失字段或空结果来推断 effect 提交、source 进展或授权。其他分类对当前版本而言是未知的，不会产生任何推断出的事项。
Provider 的 `blocked` 是粗粒度的能力不可用信号，也包含未知的 catalog model；它不能证明某个特定的必需能力缺失。仅凭据被拒但能力已接受、provider `degraded`
以及协议 `protocol.capability.optional_downgraded` 都不会产生 unsupported 事项。

事项按 RunID/code/reference 去重，并在应用 Limit 之前按该元组以逐字节字符串顺序排序。`Total` 统计本次提供快照中的去重候选事项数；`Truncated` 表示 Total 超过返回的 Items。
它不是全局积压数量，也不描述 QueryRuns 的后续页。该投影不创建任何不透明的续传游标。

独立示例使用合成引用，且不进行任何外部 I/O。
Replay 会用有界 JSON fixture 校验同一个纯函数，在类型化解码之前拒绝重复、大小写别名和非 ASCII 的对象键，
并且绝不实例化 runner、source 或 consumer。漂移分类：
`attention.replay_drift`。验证：
`pwsh -File scripts/check-attention-diagnostics-contract.ps1` 以及对应的 shell 版本。
回滚：停止调用该投影；直接检查原始 owner 事实。
