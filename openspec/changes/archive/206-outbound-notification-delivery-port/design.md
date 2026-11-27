## Context and Ownership

- Owner：orchestration maintainers。
- 范围：新增 `orchestration/outbounddelivery`（仅标准库）、参考实现 `WebhookSink` 与离线示例 `examples/outbound-delivery`。
- 非目标：全局 notification service、投递账本、跨租户推送、IM/email 实现、exactly-once、业务提交、task/mailbox 重试语义。

## Contract

```go
type Descriptor struct {
    IdempotencyKey string
    Channel        Channel
    Target         string
    Title          string
    Body           string
}

func (d Descriptor) Validate() error
func (d Descriptor) Redacted() Descriptor
func RedactedTarget(raw string) string

type DeliverySink interface {
    Deliver(ctx context.Context, d Descriptor) (Receipt, error)
}

func NewWebhookSink(cfg WebhookConfig) (*WebhookSink, error)
```

`Channel` 限定 `webhook|im`；`WebhookSink` 只实现 `webhook`，其他 channel 由宿主实现或返回 `unsupported_channel`。

## Delivery Semantics

| 观察 | 结果 |
| --- | --- |
| 2xx | 送达，`Receipt.Delivered=true` |
| 408 / 429 / 5xx | retryable，有界重试；耗尽返回 `retry_exhausted` |
| 其他状态 | terminal，`http_terminal`，不重试 |
| 网络错误 | retryable，有界重试 |
| ctx 取消 | `context_canceled`，不再发起新尝试 |
| 非 webhook channel | terminal `unsupported_channel` |
| 非法 descriptor | 在 HTTP 前返回 `ErrInvalidDescriptor` 或 `ErrUnsupportedChannel` |

- 每次尝试设置 `Idempotency-Key`；包内没有跨调用去重，不承诺 exactly-once。
- 错误信息只包含稳定 code、status 与 retryable，不包含 target path、query 或 payload。
- `MaxAttempts` 默认 3，`Client` 默认 10s timeout，`Backoff` 默认 100ms 起指数退避、上限 5s，均可注入。

## Boundaries

- delivery 重试与 task 重试、mailbox 重投完全分离；scheduler terminal 与 mailbox ack 不等于送达。
- 不新增配置键、诊断 writer 或 QueryRuns 字段；egress 策略与凭据由宿主负责。
- 接收方按 `Idempotency-Key` 去重；包不提供 durable ledger 或业务提交。

## Testing

- `descriptor_test.go`：字段边界、channel/target 校验、userinfo/fragment 拒绝、脱敏与日志不泄漏。
- `webhook_test.go`：2xx、5xx→2xx、400 终态不重试、429 重试、重试耗尽、网络错误、ctx 取消、非 webhook channel、HTTP 前校验、错误脱敏、默认配置与退避上限。
- 示例：`go run ./examples/outbound-delivery`。

## Evidence

- `go test ./orchestration/outbounddelivery/... -count=1`
- `go run ./examples/outbound-delivery`
- `openspec validate outbound-notification-delivery-port --strict`
- `bash scripts/check-docs-consistency.sh`
- `bash scripts/check-openspec-documentation-impact.sh`
- `bash scripts/check-openspec-example-impact-declaration.sh`

## Risks and Rollback

- 风险：宿主把 2xx 接收当业务成功。缓解：文档与示例固定接收方去重和业务提交 owner。
- 风险：错误日志泄漏 webhook secret。缓解：`Redacted*` 与不含 target/payload 的错误格式，并有用例覆盖。
- 回滚：删除新增包与示例；无持久化或配置迁移。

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