# outbound-delivery

演示宿主侧最小出站通知投递：`Descriptor` → `WebhookSink` → 宿主 webhook。

## 运行

```bash
go run ./examples/outbound-delivery
```

预期输出（端口随机）：

```text
outbound.delivery outcome=delivered attempts=1 status=202 target=http://127.0.0.1:PORT/[redacted]
outbound.delivery outcome=terminal code=http_terminal status=400 retryable=false attempts=1
outbound.side_effects notification_service=none ledger=none exactly_once=no retry_owner=host scheduler_terminal=not_delivery
```

## 运行时路径

`agent/scheduler result -> outbounddelivery.Descriptor -> WebhookSink.Deliver -> host webhook`

## 边界

- 只提供 reference-only descriptor 与最小 webhook sink；不建全局 notification service、投递账本或任务终态。
- 2xx 视为送达；408/429/5xx 与网络错误在 `MaxAttempts` 内有界重试；其他状态终态失败、不重试。
- 每次尝试都带 `Idempotency-Key`；接收方需按该键去重，包本身不承诺 exactly-once。
- `Descriptor.Redacted()` / `RedactedTarget()` 用于日志与诊断；错误信息不携带 target path、query 或 payload。
- scheduler terminal 或 mailbox ack 不等于送达；delivery 重试与 task 重试、mailbox 重投相互独立。
- 不新增运行时配置键、诊断字段或 QueryRuns 字段。

## 验证

```bash
go test ./orchestration/outbounddelivery/... -count=1
go run ./examples/outbound-delivery
```