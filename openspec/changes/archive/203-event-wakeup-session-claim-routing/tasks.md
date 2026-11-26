## Implementation Tasks

### Planner contract

- [x] 新增 `orchestration/wakeuprouting`：有界 `Event`、`RoutingKey`、`Affinity`/`Instances` 窄接口、`Router.Plan`、`AdmissionIntent` 与稳定错误。
- [x] 确保 planner 只做 `ResolveSession` + `List` 读取，不注册/绑定/提交/执行/ack/写 cursor。
- [x] 亲和缺失、目标实例消失、后端不可用分别 map 到 `ErrNoAffinity`/`ErrAffinityLost`/`ErrAffinityUnavailable`，不回退任意实例。
- [x] `IdempotencyKey` 由 source/event/session/thread 确定性派生。

### Tests and example

- [x] `routing_test.go`：确定性 intent、thread 身份、fail-closed 矩阵、dead instance、bounds、MemoryRegistry 端到端与只读断言。
- [x] 新增 `examples/event-wakeup-routing` 离线示例与 README，输出 `wakeup.side_effects none`。

### Documentation

- [x] 更新 `docs/runtime-module-boundaries.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md` 与 `README.md` 阶段快照。
- [x] 运行 `openspec validate event-wakeup-session-claim-routing --strict`、`go test ./orchestration/wakeuprouting/... -count=1`、`go run ./examples/event-wakeup-routing`、`bash scripts/check-docs-consistency.sh`、`bash scripts/check-openspec-documentation-impact.sh`、`bash scripts/check-openspec-example-impact-declaration.sh` 并记录结果。

### Gate evidence (2026-11-26)

- `openspec validate event-wakeup-session-claim-routing --strict`：valid。
- `go test ./orchestration/wakeuprouting/... -count=1`：通过。
- `go run ./examples/event-wakeup-routing`：输出 ready/rejected 与 `wakeup.side_effects none`。
- `bash scripts/check-docs-consistency.sh`：Docs consistency check passed。
- `bash scripts/check-openspec-documentation-impact.sh`：Documentation impact gate passed。
- `bash scripts/check-openspec-example-impact-declaration.sh`：passed。
- `git diff --check`：通过。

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