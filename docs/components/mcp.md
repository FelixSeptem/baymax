# MCP transport（MCP 传输）

## 职责

`mcp/http` 和 `mcp/stdio` 提供 MCP transport、session 和协议适配，供 tool 层显式调用。

## 拥有的事实与状态

连接状态、transport 错误、MCP request/response 和 capability facts 属于 MCP owner。

## 输入 / 输出

输入为 MCP client/server 配置和 tool request；输出为 normalized tool result 与 transport diagnostics。

## 依赖与禁止依赖

transport 可以依赖 `mcp/internal`；runtime、context 和非 MCP 包不得依赖 `mcp/internal`。

## 生命周期 / 失败 / 回滚

连接 → capability handshake → call → close。连接失败应释放资源并返回可分类错误，不改变其它工具状态。

## 可观测性

记录 endpoint profile、transport、耗时和错误类别；敏感 header 必须脱敏。

## 验证 / 来源链接

`go test ./mcp/... -count=1`；[MCP README](../../mcp/README.md)、[运行时 profile](../mcp-runtime-profiles.md)、[模块 ownership](../architecture/module-ownership.md)。
