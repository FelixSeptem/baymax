## Design

### Owner and scope

`orchestration/proactivedriver` 是宿主侧组合层。它只依赖标准库与 `orchestration/wakeuprouting`，不 import `runtime/*`、`core/runner`、scheduler、mailbox 或 Provider SDK。

- `wakeuprouting` 继续拥有事件 → routing key → `AdmissionIntent` 的只读计划。
- 宿主继续拥有 admission（`AdmitHostPlan` 或 runtime input admission）与执行入口。
- driver 只负责顺序调用，并维护进程内幂等与窗口预算；不拥有队列、租约、任务状态、终态、cursor 或 checkpoint。

### Contract

```go
type AdmitOutcome string // admitted | duplicate | rejected
type Planner interface { Plan(context.Context, wakeuprouting.Event) (wakeuprouting.AdmissionIntent, error) }
type Triggers interface { Next(context.Context) (wakeuprouting.Event, bool, error) }
type Admission interface { Admit(context.Context, wakeuprouting.AdmissionIntent) (AdmitOutcome, error) }
type Executor interface { Execute(context.Context, wakeuprouting.AdmissionIntent) error }
type Ledger interface {
    Begin(context.Context, string, time.Time) (BeginResult, error)
    Finish(context.Context, string, LedgerState, string) error
}
func New(Triggers, Planner, Admission, Executor, Ledger, Config) (*Driver, error)
func (d *Driver) Step(context.Context) (StepResult, error)
func (d *Driver) Run(context.Context) error
```

`wakeuprouting.Router` 直接满足 `Planner`；host 适配器把 `Admission`/`Executor` 映射到既有入口。

### Step semantics

1. 先检查进程内预算；耗尽返回 `ErrBudgetExhausted`，不消费 trigger。
2. `Triggers.Next` 返回事件；`ok=false` 时返回 `StepIdle`。
3. `Planner.Plan` 错误直接返回，**不**认领 ledger、不调用 admission（亲和缺失可重试）。
4. 校验 intent：session 与幂等键为有界单 token；非法返回 `ErrInvalidIntent`。
5. `Ledger.Begin` 非 fresh 时返回 `StepDuplicate`，不 admission、不执行。
6. fresh 时消耗一次预算并调用 `Admission.Admit`：
   - `admitted` → `Executor.Execute`；成功记 `succeeded` 并返回 `StepExecuted`；
   - `duplicate` → 记 `succeeded`（`admission_duplicate`），不执行，返回 `StepSkipped`；
   - `rejected` → 记 `failed`，不执行，返回 `StepRejected`；
   - 其他值 → 记 `failed`，返回 `ErrInvalidAdmissionOutcome`。
7. admission/execution 错误 → ledger 记 `failed`（使用 `context.WithoutCancel` 确保收尾），返回错误。

### Idempotency and budget bounds

- ledger 是**每进程**的一次性尝试记录；已 `failed` 的键不会自动重试，宿主需用持久 ledger 对账或换键重放。
- `MemoryLedger` 只用于测试、示例与单进程宿主；不声明重启后幂等或 exactly-once。
- 预算是进程内滑动窗口（默认 1h），不跨实例；跨实例配额仍属既有 Redis/fencing 边界之外。

### Non-goals

- 不建全局 dispatcher、消息总线、队列、跨租户调度或抢占式执行。
- 不新建 task/attempt/terminal/cursor/checkpoint 状态机，不写诊断。
- 不把 driver 的执行视为业务提交；执行结果仍由既有 runner/宿主投影。

### Testing

- 正向：一次执行、重复键去重、`Run` 到 idle 停止。
- 负向：planner 错误不认领、rejected 不执行、admission duplicate 不执行、执行错误记 failed、未知 outcome fail-closed、非法 intent 拒绝、预算耗尽不消费 trigger、缺失端口拒绝构造。
- 示例：`go run ./examples/proactive-driver` 输出 bound 执行与 unbound fail-closed。

### Evidence commands

- `go test ./orchestration/proactivedriver/... -count=1`
- `go run ./examples/proactive-driver`
- `bash scripts/check-docs-consistency.sh`
- `bash scripts/check-openspec-documentation-impact.sh`
- `bash scripts/check-openspec-example-impact-declaration.sh`
- `openspec validate bounded-proactive-trigger-loop --strict`

## Example Impact Assessment

新增示例

`examples/proactive-driver`。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-module-boundaries.md`, `examples/proactive-driver/README.md`
- 维护 owner：orchestration maintainers
- 验证证据：`go test ./orchestration/proactivedriver/... -count=1`, `go run ./examples/proactive-driver`, `bash scripts/check-docs-consistency.sh`, `openspec validate bounded-proactive-trigger-loop --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 新增 proactivedriver 有界组合边界 |
| components | 无需文档变更（附理由） | — | orchestration maintainers | 理由：新增包只组合既有 owner，无持久化组件 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键或运行时默认值 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 驱动契约与测试索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段或 writer |
| examples | 修改文档 | `examples/proactive-driver/README.md` | orchestration maintainers | 新增离线闭环示例 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | orchestration maintainers | 示例入口与契约测试 |
| best practices | 修改文档 | `docs/runtime-module-boundaries.md` | orchestration maintainers | 单 worker、无 dispatcher、ledger 可注入 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | Q 状态与范围 |

## Risks and rollback

- 风险：driver 被扩展成全局调度器。缓解：窄接口与包文档固定单 worker；示例输出 `dispatcher=none`。
- 风险：进程内 ledger 被误当作 durable 幂等。缓解：命名与文档明确 MemoryLedger 仅进程内，failed 键不自动重试。
- 回滚：删除新增包与示例；无配置、持久化或既有 owner 变更。