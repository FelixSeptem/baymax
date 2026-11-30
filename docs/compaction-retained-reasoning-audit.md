# 上下文压缩保留边界核查（Plan Notebook 与推理状态）

本文回答路线图 W 候选的问题：semantic compaction 切割上下文时，React Plan Notebook 与推理状态是否作为一等公民保留。

结论：**不存在“压缩丢弃 plan notebook / 推理”的代码路径，但压缩也不承诺保留它们**。压缩只重写模型请求里消息的正文，plan notebook 属于 runner 的控制面对象，推理摘要只存在于事件流。三者边界如下，均由契约测试固定。

## 1. 压缩的输入与输出范围

压缩入口为 [assembler.go](../context/assembler/assembler.go) 的 `Assemble` → [context_pressure_recovery.go](../context/assembler/context_pressure_recovery.go) 的 `applyPressureCompactionAndSwapback` / `applyCompaction`。

| 事实 | 结论 | 证据 |
| --- | --- | --- |
| 重写对象 | 仅 `ModelRequest.Messages[].Content` | [compactor.go](../context/assembler/compactor.go) 两个 compactor 的消息循环 |
| `ModelRequest.Input` | 只参与 token 估算，不被改写 | [context_pressure_recovery.go](../context/assembler/context_pressure_recovery.go) 的 `estimateContextTokens` |
| `ModelRequest.ToolResult` | 只参与 token 估算，不被改写 | 同上；compaction 结果只回写 `Messages` |
| 消息数量 | truncate/semantic 都不删除消息（删除只发生在 prune 分支） | [context_pressure_recovery.go](../context/assembler/context_pressure_recovery.go) 的 warning/danger/emergency 分支 |

因此：压缩能降低的只有 message 正文体积；`Input` 与 `ToolResult` 的体积由宿主投影与请求投影 owner 负责约束。

## 2. system 与 protected 消息

两个 compactor 在改写前都会短路：

- truncate：[compactor.go](../context/assembler/compactor.go) 对 `role == system` 或 `isProtectedMessage` 的消息直接 append 原消息。
- semantic：同样的判断发生在语义摘要之前，system/protected 消息不会进入摘要模型。

protected 词表来自 context assembler 的 `protection.critical_keywords` / `immutable_keywords`（默认 `critical` / `immutable`），见 [runtime-config-diagnostics.md](runtime-config-diagnostics.md)。

含义：如果宿主确实把 plan 状态放进 system 消息，压缩会原样保留；但这属于宿主的消息构造，不是压缩对 plan notebook 的支持。

## 3. React Plan Notebook 归属

| 事实 | 结论 | 证据 |
| --- | --- | --- |
| 创建 | 仅在 `runtime.react.plan_notebook.enabled` 时创建进程内对象 | [runner.go](../core/runner/runner.go) 的 `newReactPlanNotebook` |
| 变更 | 由 `applyReactPlanNotebookAction` 在迭代边界推进版本 | [runner.go](../core/runner/runner.go) 的 plan notebook action 路径 |
| 使用 | 仅用于 plan-change hook 与 diagnostics 快照 | `snapshotReactPlanDiagnostics` 调用点 |
| 是否进入模型请求 | 否。`toModelRequest` 只复制 `Input`/`Messages`/`ToolResult` | [runner.go](../core/runner/runner.go) 的 `toModelRequest` |

结论：plan notebook 是 runner 的控制面状态，**不在压缩输入中**。压缩既不可能丢弃它，也不会让模型看到它。宿主要观察 plan 状态，应使用 plan-change hook 或 diagnostics 快照，而不是从模型请求或压缩结果推断。

参考实现：[react_plan_notebook.go](../core/runner/react_plan_notebook.go)、[react-plan-notebook-loop 示例](../examples/agent-modes/react-plan-notebook-loop/)。

## 4. 推理状态

| 事实 | 结论 | 证据 |
| --- | --- | --- |
| 消息结构 | `types.Message` 只有 `Role` 与 `Content` | [types.go](../core/types/types.go) 的 `Message` |
| 推理摘要 | 只有事件常量与流式事件语义 | [types.go](../core/types/types.go) 的 `ModelEventTypeResponseReasoningDelta` |
| 消息投影 | 当前没有 adapter/runner 把推理摘要写回消息 | 生产代码中该常量仅定义、未作为消息来源 |

结论：推理摘要不在压缩输入中，**压缩不能保留、压缩或恢复推理状态**。若后续需要“保留推理 + 压缩”，必须在既有 context 压缩同域内新增显式“推理 → 消息”投影、配置、诊断标注与阈值治理，并单独提案；不得通过文档或示例声称压缩已保留推理。

## 5. 契约断言

`context/assembler/compaction_retention_audit_test.go` 固定以下不变量：

| 用例 | 断言 |
| --- | --- |
| `TestCompactionRetainsSystemAndProtectedMessages` | warning zone + truncate：system/protected 原样保留、长消息被 squash、消息数量不变、`Input`/`ToolResult` 不变 |
| `TestSemanticCompactionSkipsSystemAndProtectedMessages` | semantic：摘要模型只收到可压缩消息、system/protected 逐字节保留、消息数量与 `ToolResult` 不变 |

聚焦命令：`go test ./context/assembler/... -count=1`。

## 6. 重开条件

满足任一条件时重开本方向，且必须在同一 context 压缩域内以增量任务吸收：

1. 产品要求模型在压缩后仍能看到此前的推理摘要 → 新增显式投影与配置，禁止默认开启。
2. 产品要求 plan notebook 进入模型可见面 → 由 `core/runner` 明确构造 system 消息，并纳入模型可见面 provenance 契约，不由压缩推断。
3. 需要压缩 `ToolResult` 体积 → 由请求投影或宿主投影 owner 处理，不扩展到 assembler 的 message 压缩语义。

## 7. 非目标

- 不改变压缩算法、保留集合、默认阈值或 fallback 策略。
- 不新增配置键、QueryRuns 字段或诊断 writer。
- 不把 plan notebook 或推理摘要纳入模型可见面。
