# Observability（可观测性）

## 职责

observability 提供 event recorder、timeline、diagnostics、export 和 replay 所需的可验证事实。

## 拥有的事实与状态

事件 schema、写入顺序、脱敏结果、查询投影和导出 bundle 由 observability owner 管理。

## 输入 / 输出

输入是各组件发出的 runtime events；输出是 bounded timeline、diagnostics query 和 replay fixture。

## 依赖与禁止依赖

允许依赖标准库和稳定的 runtime 抽象；禁止反向调用业务组件改变执行。

## 生命周期 / 失败 / 回滚

事件写入失败必须可观测；导出失败不改变已完成 runtime outcome。fixture 生成不访问网络。

## 可观测性

本组件本身是诊断单写入口，禁止新增旁路 recorder。

## 验证 / 来源链接

`go test ./observability/... ./runtime/diagnostics/... -count=1`；[诊断回放](../diagnostics-replay.md)、[数据与事件流](../architecture/data-event-flow.md)。
