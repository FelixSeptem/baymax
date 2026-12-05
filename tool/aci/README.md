# tool/aci 组件说明

## 功能域

`tool/aci` 提供 provider-neutral 的工具 ACI 离线契约：固定描述模板、统一截断协议与参数保真诊断。

## 架构设计

- `RenderToolDescription` 按固定章节顺序渲染描述，参数按名称排序，超限 fail-closed。
- `EnforceTruncation` 支持 `head`、`tail`、`head_tail`，只按 UTF-8 rune 边界切分，并返回全量 digest。
- `CheckParameterFidelity` 只读校验 schema/args，报告必填、未知参数、类型与枚举问题，不修改入参。

## 关键入口

- `aci.go`

## 边界与依赖

- 纯函数：无 I/O、无时钟、无随机数、无模型调用、不执行工具。
- 不写 RuntimeRecorder，不替代 `tool/local` 的执行路径或 `tool/surfaceprojection` 的披露投影。
- 不定义 provider 私有字段或 SDK 映射。

## 配置与默认值

- 无独立运行时配置项。
- 描述上限缺省 4096 字节；截断上限缺省 65536 字节，最小 64 字节；截断策略缺省 `head_tail`。

## 可观测性与验证

- `go test ./tool/aci -count=1`
- 输出中的 `Digest`、`FullDigest`、`SchemaDigest`、`ArgsDigest` 可用于宿主审计与漂移检测。

## 扩展点与常见误用

- 扩展点：新增章节或问题分类时保持 additive，并补充契约测试与文档。
- 常见误用：把 `Truncated=true` 的内容当作完整证据；必须同时读取 `FullDigest` 与原始字节数。
- 常见误用：忽略 `ReferencePresent=false`；截断且无引用时应由宿主显式处理证据缺口。
