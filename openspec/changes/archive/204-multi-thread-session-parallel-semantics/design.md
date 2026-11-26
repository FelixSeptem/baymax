## Design

### Owner and scope

本提案是语义决策，不引入新 owner。既有 owner 保持不变：

- `core/runner`：active Run 注册、runtime input（steering/follow-up）、event cursor。
- `core/checkpoint` 与 `core/types`：checkpoint 索引、`NativeCheckpointRef`、terminal outcome arbiter。
- `orchestration/teams`：任务级并行与投票。
- `orchestration/wakeuprouting`：事件 → routing key → admission intent。

决策文档位于 `docs/multi-thread-session-parallel-semantics.md`，只引用这些 owner 的现有代码与 spec，不复制会漂移的实现细节。

### Decision record

1. thread = session 内因果 Run 链标识；不参与实例亲和，不构成并行执行单元。
2. 受支持契约：一个 session 同时最多推进一个 active Run；会话内顺序续写用 follow-up。
3. session 内并行 thread 在 0.x 显式 unsupported；不建 per-thread lane、checkpoint 索引、cursor 或 session 级并行终态。
4. 并行表达走既有 owner：`orchestration/teams` 或独立 session；teams 不得被声明为 session thread 支持。
5. 跨 Run 会话级一致性由 source 通过 `ProtocolRunAdmission` 投影声明；runtime 只保证单 Run 内部语义，不按 session 排队或加锁。

### Evidence basis

决策以现有实现为证据，关键锚点：

- `core/runner/control.go:206`：`beginActiveRun` 仅按 `runID` 去重并检查全局上限。
- `core/runner/runtime_input.go:106`：单 steering 槽挂在 `ActiveRunControl` 上；follow-up 为有界 FIFO。
- `core/runner/runtime_input.go:46`：`PromoteRuntimeFollowUp` 由宿主显式调用，生成新的因果 Run。
- `core/types/durable_continuation.go:49`：`NativeCheckpointRef` 携带 run/session，无 thread。
- `core/runner/realtime.go:560`：cursor 值 `session:run:seq`；`cursor_store.go:13` 按 session 持久化。
- `core/types/terminal_outcome.go:243`：每 Run first-terminal-wins。
- `orchestration/teams/engine.go:625`：worker pool 并行，teams 自持 `TaskRecord`。
- `orchestration/wakeuprouting/routing.go:42`：thread 仅进入 routing 身份。

### Reverse-decision impact list

若改为「thread = 并行执行单元」，必须先完成：

| 影响面 | 必需改造 | 不得触碰的边界 |
| --- | --- | --- |
| runtime input | lane 键改为 `(SessionID, ThreadID)`；每 thread 单 steering + 有界 follow-up；重定义 session 级背压、去重与提升语义 | 不得产生两套 follow-up 提升语义 |
| checkpoint key | thread 以 additive + nullable 进入 ref/store 索引/restore resolver；旧 checkpoint 保持可恢复 | 不得让一个 thread 读到另一 thread 的恢复材料 |
| event cursor | 改为 per `(SessionID, ThreadID)`，同步序号校验、TTL、Redis key、回落规则与旧值处理 | 不得静默复用 session 单值 cursor |
| terminal arbiter | 每 thread 继续复用 first-terminal-wins；session 终态由显式聚合发布 | 不得新增平行 terminal state machine |
| 连带面 | 并发准入投影、诊断字段（additive + nullable + default）、claim 身份、亲和与恢复证据 | 不得扩大 cross-machine 声明 |

### Negative cases as reopening gate

重开决策前必须有测试覆盖：并行 thread 不共享 pending slot / follow-up 队列 / terminal outcome / session cursor / checkpoint 索引；teams 不被当作 session thread。缺少任一项即保持 unsupported。

### Testing

本提案无代码变更，验证以门禁与文档一致性为主：

- `openspec validate multi-thread-session-parallel-semantics --strict`
- `bash scripts/check-docs-consistency.sh`
- `bash scripts/check-openspec-documentation-impact.sh`
- `bash scripts/check-openspec-example-impact-declaration.sh`

### Non-goals

- 不实现并行 thread，不给出现有 unsupported 能力的示例。
- 不引入平行 terminal/decision 语义，不用 teams 并行冒充 session thread。
- 不新增配置键、诊断字段或公开 API。

## Example Impact Assessment

无需示例变更（附理由）：本提案是纯语义决策，不新增运行时能力、配置或契约实现；现有 `examples/team-*` 与 session follow-up 示例已分别表达「orchestration 层并行」和「会话内顺序续写」。若新增「并行 thread」示例，会与 unsupported 声明冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/multi-thread-session-parallel-semantics.md`, `docs/README.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：runtime maintainers
- 验证证据：`bash scripts/check-docs-consistency.sh`, `bash scripts/check-openspec-documentation-impact.sh`, `bash scripts/check-openspec-example-impact-declaration.sh`, `openspec validate multi-thread-session-parallel-semantics --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 冻结 thread 语义与 session active Run 契约，附 8 项 owner 证据 |
| components | 无需文档变更（附理由） | — | runtime maintainers | 理由：无新增包、组件或依赖方向变化 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 明确未新增 API，只冻结 thread 的解释边界与 unsupported 声明 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段、事件或 writer |
| examples | 无需文档变更（附理由） | — | runtime maintainers | 理由：纯语义决策，新增并行 thread 示例会误导为已支持 |
| CLI/integration | 无需文档变更（附理由） | — | runtime maintainers | 理由：无 CLI、配置或 integration 入口变化 |
| best practices | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 宿主指引：并行用 teams 或独立 session，因果续写用 follow-up |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | P 项状态、范围与重开条件 |

## Risks and rollback

- 风险：读者把影响清单当作已支持承诺。缓解：决策与宿主指引重复声明 unsupported，示例刻意不新增。
- 风险：thread 被误用于输入分区。缓解：负向用例明确共享 lane 属越权，并要求重开提案提供测试。
- 回滚：删除新增文档与三处状态更新；无代码、配置或持久化变更。