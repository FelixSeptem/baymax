## Implementation Tasks

### Descriptor

- [x] 新增 `orchestration/outbounddelivery`：`Descriptor`/`Channel`/`DeliverySink` 与有界校验。
- [x] `Validate` 对 idempotency key、channel、webhook target、title/body 做 fail-closed 校验；拒绝 userinfo 与 fragment。
- [x] `Redacted`/`RedactedTarget`/`String` 提供日志安全投影。

### Webhook sink

- [x] `NewWebhookSink` 默认 3 次尝试、10s client timeout、指数退避上限 5s，均可注入。
- [x] `Deliver` 每次尝试设置 `Idempotency-Key`；2xx 送达、408/429/5xx 与网络错误有界重试、其他状态终态。
- [x] 错误使用 `DeliveryError` 稳定 code/status/retryable，不泄漏 target path/query 或 payload；ctx 取消不再发起尝试。

### Tests and example

- [x] `descriptor_test.go` 与 `webhook_test.go` 覆盖正向/负向/边界与脱敏。
- [x] 新增 `examples/outbound-delivery` 与 README，输出 `notification_service=none`。

### Documentation

- [x] 更新 `docs/runtime-module-boundaries.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md` 与 `README.md`。
- [x] 运行门禁并记录结果。

### Gate evidence

- `openspec validate outbound-notification-delivery-port --strict` → valid。
- `go test ./orchestration/outbounddelivery/... -count=1` → ok。
- `go run ./examples/outbound-delivery` → 输出 `outcome=delivered`、`outcome=terminal`、`notification_service=none`。
- `bash scripts/check-docs-consistency.sh` → passed。
- `bash scripts/check-openspec-documentation-impact.sh` → passed。
- `bash scripts/check-openspec-example-impact-declaration.sh` → passed。

## Example Impact Assessment

新增示例

`examples/outbound-delivery`。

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