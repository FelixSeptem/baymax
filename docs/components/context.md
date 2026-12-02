# Context（上下文）

## 职责

`context` 负责 canonical context、预算投影、压缩和 handoff，不负责 Provider SDK 调用。

## 拥有的事实与状态

上下文条目、预算、压缩结果、引用/检索证据和投影元数据由 context owner 管理。

## 输入 / 输出

输入为宿主 context、历史、retriever 和预算；输出为只读 snapshot 与 projection evidence。

## 依赖与禁止依赖

可依赖标准库和 context 内部模块；禁止直接导入 Provider 官方 SDK 或 `mcp/internal`。

## 生命周期 / 失败 / 回滚

先校验预算与 scope，再按策略投影；超预算使用 bounded compaction，失败保留原 snapshot。

## 模型可见面 provenance 不变量

宿主投影材料进入模型请求前，若宿主 resolver 实现 `hostprojection.ProvenanceResolver`，assembler 会强制“每个模型可见条目都有可校验 provenance”：reference/digest 必须与被 admit 的 descriptor 一致，length 必须等于解析后 role+content 的字节数；缺失、结构非法或不一致分别以 `host_context.provenance_missing`、`host_context.provenance_malformed`、`host_context.provenance_mismatch` fail-closed，且不注入部分材料。记录只含 reference/digest/length，默认不保留原文，也不构成授权或业务提交。未实现该接口的 resolver 保持既有约定式行为。

## 压缩保留边界

bounded compaction 只重写 `ModelRequest.Messages` 的正文，system 与 protected 消息原样保留；`ModelRequest.Input` 与 `ModelRequest.ToolResult` 只参与 token 估算、不被改写。React Plan Notebook 是 `core/runner` 的控制面对象，推理摘要只走事件流，两者都不在压缩输入中。详细核查与重开条件见 [上下文压缩保留边界核查](../compaction-retained-reasoning-audit.md)。

## 压缩前置阶梯

`context_assembler.pre_compaction.enabled=true` 时，在压力分区与 token 估算之前依次执行两个纯函数 shaper：

1. 单条工具结果预算：超过 `tool_result_max_runes` 的非保护 `role=tool` 消息替换为 `[tool_result_ref digest=<sha256-12> chars=<n>]` 加有界前缀。
2. 读时投影：工具结果数量超过 `keep_recent_tool_results` 时，更早的非保护工具结果替换为 `[tool_result_elided digest=<sha256-12> chars=<n>]`。

两者都不原地修改输入切片、不删除消息、不写 journal/spill/handoff，也不改变终态语义；system 与 protected 消息逐字节保留。占位只保留 digest 与原始长度，正文不由 assembler 保存，宿主如需重建应使用自己的工具结果存储。诊断计数写入 `AssembleStage` 的 `pre_compaction_*` additive 字段。

## 可观测性

输出 projection evidence，由 recorder 记录原因、预算和 fallback，不写入 Provider 私有字段。

## 验证 / 来源链接

`go test ./context/... -count=1`；[context README](../../context/README.md)、[context 设计](../context-assembler-phased-plan.md)、[运行生命周期](../architecture/runtime-lifecycle.md)。
