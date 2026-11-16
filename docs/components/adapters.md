# Adapters（适配器与集成）

## 职责

adapter/integration 提供外部模型、工具、MCP 和测试 fixture 的 onboarding、manifest、conformance 与 replay。

## 拥有的事实与状态

adapter capability、manifest、版本和 conformance evidence 属于 adapter owner；runtime 不自动发现外部 adapter。

## 输入 / 输出

输入是显式注册的 adapter 和 fixture；输出是 capability verdict、replay evidence 和迁移提示。

## 依赖与禁止依赖

适配器通过公开接口接入，不得依赖 `mcp/internal` 或隐式全局 registry。

## 生命周期 / 失败 / 回滚

manifest 校验 → capability negotiation → conformance/replay。失败时拒绝准入，回滚到上一个显式版本。

## 可观测性

记录 adapter id、版本、能力和失败 reason code，不记录 credential。

## 验证 / 来源链接

`bash scripts/check-adapter-conformance.sh`；[模板索引](../external-adapter-template-index.md)、[迁移映射](../adapter-migration-mapping.md)、[数据与事件流](../architecture/data-event-flow.md)。
