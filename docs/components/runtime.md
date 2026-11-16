# Runtime Services（运行时服务）

## 职责

`runtime/*` 提供配置、诊断、安全、checkpoint 和运行辅助能力，保持与 MCP transport 的边界。

## 拥有的事实与状态

配置快照、诊断查询、session/run metadata、安全 redaction 和 checkpoint facts 由对应 runtime 子包拥有。

## 输入 / 输出

输入是宿主配置、事件和查询；输出是 validated snapshot、diagnostics 和 replay bundle。

## 依赖与禁止依赖

runtime 不得依赖 `mcp/http` 或 `mcp/stdio`；跨层调用通过抽象接口。

## 生命周期 / 失败 / 回滚

配置采用 `env > file > default`；热更新先校验，非法值 fail-fast + 原子回滚。

## 可观测性

runtime 产生的事件统一进入 RuntimeRecorder，查询字段遵循 additive + nullable + default。

## 验证 / 来源链接

`go test ./runtime/... -count=1`；[配置诊断](../runtime-config-diagnostics.md)、[模块边界](../runtime-module-boundaries.md)、[设计原则](../architecture/design-principles.md)。
