## Why

主动式驱动（Q，归档 205）已经能把事件 → wakeup plan → admission → execution 串成有界闭环，但闭环结果没有面向用户的出站 owner：现有最接近的能力只有安全告警异步投递与 A2A callback/channel sink，IM、email、webhook 与桌面通知都没有参考实现。宿主若要把主动行为形成用户闭环，必须自建投递、重试、幂等与脱敏，容易把 scheduler terminal 误当送达，或引入全局 notification service。

本提案交付 reference-only 出站 descriptor 与最小 webhook `DeliverySink`，把投递重试、终态分类和日志脱敏固定为宿主可注入的端口，不改变既有任务、调度或 mailbox 语义。

## What Changes

- 新增 `orchestration/outbounddelivery`：`Descriptor`（idempotency key、channel、target、title、body）与 `DeliverySink` 端口。
- `Descriptor.Validate` 对字段做有界校验并 fail-closed；webhook target 必须是绝对 http(s) URL，且不带 userinfo 或 fragment。
- 提供 `Descriptor.Redacted`、`RedactedTarget` 与 log-safe `String`；错误信息不携带 target path/query 或 payload。
- 新增 `WebhookSink`：每次尝试设置 `Idempotency-Key`；2xx 送达，408/429/5xx 与网络错误在 `MaxAttempts` 内有界重试，其他状态终态失败；HTTP client 与 backoff 可注入。
- 新增 `examples/outbound-delivery` 离线示例：本机 httptest 接收 webhook，输出送达与终态分类，以及无 notification service/ledger 的副作用声明。
- 更新模块边界、contract index、roadmap 与 README。

## Capabilities

### New Capabilities

- `outbound-notification-delivery-port`: 定义 reference-only 出站通知 descriptor、webhook 投递分类/重试/幂等头/脱敏契约，以及「scheduler terminal 不等于送达」的边界。

### Modified Capabilities

- 无。scheduler、mailbox、outboxbridge 与 A2A callback/channel 语义均不变；本提案只新增宿主侧投递端口。

## Impact

- 代码：`orchestration/outbounddelivery`（新增）。
- 测试：`orchestration/outbounddelivery/descriptor_test.go`、`orchestration/outbounddelivery/webhook_test.go`。
- 示例：`examples/outbound-delivery`（新增）。
- 配置/诊断：无新增运行时配置键、QueryRuns 字段或诊断 writer。
- 兼容性：纯新增包；未接入的宿主行为不变。
- 风险：宿主把 delivery 重试当成 task/mailbox 重试，或把 2xx 接收当业务提交。缓解：包文档、示例与 contract index 固定「delivery 只负责传送、接收方按幂等键去重、不承诺 exactly-once」。
- 回滚：删除新增包与示例即可；无持久化格式或配置变更。

## Example Impact Assessment

新增示例

`examples/outbound-delivery` 演示 descriptor → webhook sink 的送达/终态分类与脱敏日志，并输出无 notification service/ledger 的副作用声明。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-module-boundaries.md`, `examples/outbound-delivery/README.md`
- 维护 owner：orchestration maintainers
- 验证证据：`go test ./orchestration/outbounddelivery/... -count=1`, `go run ./examples/outbound-delivery`, `bash scripts/check-docs-consistency.sh`, `openspec validate outbound-notification-delivery-port --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 新增 outbounddelivery 宿主投递端口边界 |
| components | 无需文档变更（附理由） | — | orchestration maintainers | 理由：新增包只含 descriptor 与 webhook sink，无持久化组件 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键或运行时默认值 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 投递契约与测试索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段或 writer；脱敏仅用于宿主日志 |
| examples | 修改文档 | `examples/outbound-delivery/README.md` | orchestration maintainers | 新增本机 webhook 示例 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 示例入口与契约测试 |
| best practices | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 送达分类、幂等头、脱敏与不承诺 exactly-once |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | R 状态与范围 |