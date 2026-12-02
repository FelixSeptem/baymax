# Tools（工具）

## 职责

工具层提供本地 tool 生命周期、schema、调用隔离和统一结果；MCP transport 由独立组件负责。

## 拥有的事实与状态

tool schema、调用 attempt/completion、超时、取消和错误隔离属于 tool owner。

## 输入 / 输出

输入是已准入的 tool call；输出是结构化 result、错误和 diagnostics。

## 依赖与禁止依赖

可依赖 context、runtime policy 和 observability；不得绕过 runner 直接改变 terminal outcome。

## 生命周期 / 失败 / 回滚

schema admission → execute → normalize → record。单工具失败默认隔离并按 policy 决定是否终止；无隐式重试。

## 可观测性

所有调用通过 recorder 记录 bounded 输入摘要、耗时、结果类别和 rollback note。

## 工具面投影

`tool/surfaceprojection` 提供 `tool_surface_projection.v1`：宿主在已准入工具快照上先应用 deny/allow，再决定完整或延迟披露。被拒工具不进入模型可见面；延迟条目只保留名称、描述、schema digest 与原始字节数，`schema_present=false`，不携带 schema 正文。

接入顺序固定为：admission → `surfaceprojection.Project` → 宿主构造模型请求。该包只计算有界结果，不执行工具、不调用模型、不访问网络/文件系统、不写 `RuntimeRecorder`。策略值（`DeferSchemas`、`MaxFullSchemas`、deny/allow）由宿主提供，授权仍由宿主负责。

## 验证 / 来源链接

`go test ./tool/... -count=1`；[tool schema audit](../../tool/schemaaudit/README.md)、[tool surface projection](../../tool/surfaceprojection/README.md)、[local tool](../../tool/local/README.md)。架构边界见[设计原则](../architecture/design-principles.md)和[数据与事件流](../architecture/data-event-flow.md)。
