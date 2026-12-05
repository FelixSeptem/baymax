# 工具 ACI 契约

`tool/aci` 提供 provider-neutral、纯离线的工具 ACI（Agent-Computer Interface）契约，版本为 `tool_aci_contract.v1`。它把三件容易漂移的事情固定下来：工具描述模板、统一的输出截断协议、参数保真诊断。该包不执行工具、不访问网络或文件、不写 RuntimeRecorder，也不修改任何运行时配置。

## 描述模板

`RenderToolDescription` 按固定章节顺序渲染描述：`Purpose`、`Use when`、`Avoid when`、`Parameters`、`Side effects`、`Failure modes`、`Output`。参数按 `name` 排序，重复参数名或缺失工具名/用途会返回 `aci_schema_drift`。`MaxBytes` 缺省 4096；渲染结果超过上限时返回 `aci_description_overflow`，不会静默截断。输出包含 `Text`、`Bytes` 与 SHA-256 `Digest`。

## 截断协议

`EnforceTruncation` 是唯一的工具输出截断入口，支持 `head`、`tail` 与 `head_tail`（缺省）。`MaxBytes` 缺省 65536，最小 64 且必须大于 marker 长度；marker 缺省为 `...[truncated]...` 包裹的一行。切分只发生在 UTF-8 rune 边界，保证返回内容仍是合法 UTF-8。

结果同时给出 `Truncated`、`OriginalBytes`、`ReturnedBytes`、`FullDigest`、`Strategy`、`Marker`、`EvidenceReference` 与 `ReferencePresent`。`FullDigest` 始终覆盖截断前的完整内容，宿主可以用它校验截断证据；`ReferencePresent=false` 表示没有提供可恢复引用，宿主必须显式处理该证据缺口。截断后的内容不得被当作完整证据使用。

## 参数保真

`CheckParameterFidelity` 只读检查 schema 与 args 的一致性，不修改调用方 map。它支持 object schema 的 `type`、`properties`、`required` 与 `additionalProperties`，并报告：

- `missing_required`：必填参数缺失。
- `unexpected_argument`：`additionalProperties=false` 时出现未声明参数；未声明该字段时保持宽松。
- `type_mismatch`：string/boolean/integer/number/object/array/null 不匹配；整数接受无小数部分的 JSON 数值。
- `enum_mismatch`：值不在 `enum` 中。

结果包含 `OK`、`Issues`、`SchemaDigest` 与 `ArgsDigest`。schema 非 object、`properties`/`required`/`additionalProperties` 结构非法或无法序列化时返回 `aci_schema_invalid`，fail-closed。

## 边界

- 该包只做离线诊断与规范化，不参与 `tool/local` 的执行、sandbox、middleware、retry 或 lifecycle。
- 不替代 `tool/surfaceprojection` 的披露投影，也不定义 provider 私有字段或 SDK 映射。
- 不新增运行时配置键、CLI、示例或生产集成入口。

验证：`go test ./tool/aci -count=1`。回滚会删除 `tool/aci`、其测试与本节文档，不影响既有工具执行、披露或结果回灌行为。
