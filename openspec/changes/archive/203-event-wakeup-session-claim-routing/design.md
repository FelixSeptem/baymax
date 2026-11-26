## Design

### Owner and scope

`orchestration/wakeuprouting` 是只读 planner。`orchestration/instanceregistry` 继续拥有实例心跳与 session affinity；`orchestration/mailbox.AdmitHostPlan` 与 `core/runner` 的 runtime input admission 继续拥有受理；`host/sourceadapter` 继续拥有来源事件、cursor 与确认。

本包不注册实例、不绑定 session、不提交 admission、不执行 handler、不 ack、不推进 cursor，也不新建全局 dispatcher、消息总线或跨租户调度。

### Contract

```go
type RoutingKey struct { SessionID, ThreadID string }
type Event struct { EventID, SourceID string; Key RoutingKey; ReceivedAt time.Time }
type AdmissionIntent struct {
    EventID, SourceID, SessionID, ThreadID string
    InstanceID, Endpoint string
    IdempotencyKey string
}
type Affinity interface { ResolveSession(context.Context, string) (string, error) }
type Instances interface { List(context.Context) ([]instanceregistry.InstanceInfo, error) }
func NewRouter(Affinity, Instances) (*Router, error)
func (r *Router) Plan(context.Context, Event) (AdmissionIntent, error)
```

`Affinity`/`Instances` 是窄接口，由 `instanceregistry.Registry` 满足；router 在类型层面就无法注册、绑定或注销。

### Planning rules

1. 事件、source、session、thread、endpoint 均为有界 token；thread 为空表示 session 级路由。
2. `ResolveSession` 无绑定 → `ErrNoAffinity`；目标消失 → `ErrAffinityLost`；后端错误 → `ErrAffinityUnavailable`。绝不回退到 `List` 中的任意实例。
3. `List` 只用于解析 endpoint；owner 不在 live 列表 → `ErrAffinityLost`。
4. `IdempotencyKey = sha256(source, event, session, thread)`，同一唤醒重放得到同一身份；宿主仍自行 CAS 去重。
5. 成功只返回 intent，不调用任何 admission/executor/ack/cursor API。

### Non-goals

- 不做抢占式执行、全局队列、消息总线或跨租户调度。
- 不声明 cross-machine：路由结果仍需 registry/fencing 证据支撑；无 Redis 协调时保持同机边界。
- 不把 intent 的成功生成解释为已受理、已执行或业务已提交。

### Placement and dependencies

新包只依赖标准库与 `orchestration/instanceregistry`，不依赖 `runtime/*`、MCP transport、Provider SDK 或 `observability/*`。依赖方向保持 orchestration → core types（间接）与同层只读组合，不产生回边。

### Testing

- `routing_test.go`：确定性 intent 与幂等键；thread 改变幂等身份；unbound/lost/unavailable 全部 fail-closed；owner 不在 live 列表 → `ErrAffinityLost`；bounds 与缺失 `received_at`；MemoryRegistry 端到端（bind → plan → unregister）。
- 只读性：测试用只实现 `ResolveSession`/`List` 的窄接口，并在每次 Plan 后断言只发生读调用。
- 示例：`go run ./examples/event-wakeup-routing` 输出 bound/unbound 与 `wakeup.side_effects none`。

### Evidence commands

- `go test ./orchestration/wakeuprouting/... -count=1`
- `go run ./examples/event-wakeup-routing`
- `bash scripts/check-docs-consistency.sh`
- `bash scripts/check-openspec-documentation-impact.sh`
- `bash scripts/check-openspec-example-impact-declaration.sh`
- `openspec validate event-wakeup-session-claim-routing --strict`

## Example Impact Assessment

新增示例：`examples/event-wakeup-routing`。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-module-boundaries.md`, `examples/event-wakeup-routing/README.md`
- 维护 owner：orchestration maintainers
- 验证证据：`go test ./orchestration/wakeuprouting/... -count=1`, `go run ./examples/event-wakeup-routing`, `bash scripts/check-docs-consistency.sh`, `openspec validate event-wakeup-session-claim-routing`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | wakeuprouting 只读边界 |
| components | 无需文档变更（附理由） | — | orchestration maintainers | 理由：纯 planner，无持久化/配置组件 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键或校验规则 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 契约与测试索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段或 writer |
| examples | 修改文档 | `examples/event-wakeup-routing/README.md` | orchestration maintainers | 新增离线示例 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 示例入口与契约测试 |
| best practices | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 唤醒 ≠ 执行/ack/commit |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | O 状态与范围 |

## Risks and rollback

- 风险：宿主把 intent 当受理结果。缓解：命名与文档固定 Plan-only，并在示例输出显式 `wakeup.side_effects none`。
- 风险：亲和缺失时回退到任意实例。缓解：Planner 只使用 `ResolveSession`，缺失即 fail-closed。
- 风险：路由被当作 cross-machine 证据。缓解：文档要求 registry/fencing 证据；无 Redis 协调保持同机边界。
- 回滚：删除新增包与示例；无配置、诊断或持久化变更。