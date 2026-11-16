# Provider adapters（提供方适配器）

## 职责

`model/<provider>` 将 canonical request 投影为 OpenAI、Anthropic、Gemini 等 provider-native 请求，并将响应还原为 runtime 事实。

## 拥有的事实与状态

协议字段映射、能力声明、原生错误分类和请求投影属于 provider adapter；全局路由和 runtime 选择不属于 adapter。

## 输入 / 输出

输入为 SDK-neutral model request；输出为 normalized response、usage、tool calls 和 provider diagnostics。

## 依赖与禁止依赖

只在 `model/<provider>` 引入官方 SDK；不得让 context、runtime 或 orchestration 直接依赖 SDK。

## 生命周期 / 失败 / 回滚

能力 admission → native projection → call → normalize。投影失败不发送请求；重试/回滚由宿主 policy 决定。

## 可观测性

通过 recorder 记录 provider、model、usage 和可公开错误分类，禁止写入 credential 或完整 prompt。

## 验证 / 来源链接

`go test ./model/... -count=1`；[model README](../../model/)、[API reference](../api-reference-d1.md)、[设计原则](../architecture/design-principles.md)。
