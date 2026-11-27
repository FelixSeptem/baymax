## Implementation Tasks

### Driver contract

- [x] 新增 `orchestration/proactivedriver`：`Triggers`/`Planner`/`Admission`/`Executor`/`Ledger` 窄接口，`Driver.Step/Run` 与 `Config`。
- [x] 每个幂等键只发起一次 admission；非 fresh 键返回 `duplicate`，不执行。
- [x] planner 错误不认领 ledger、不调用 admission；rejected 不执行；未知 outcome fail-closed。
- [x] 进程内窗口预算耗尽时返回 `ErrBudgetExhausted` 且不消费 trigger。
- [x] `MemoryLedger` 仅进程内，文档明确不提供重启幂等或 exactly-once。

### Tests and example

- [x] `driver_test.go`：执行/去重、rejected、planner 错误、非法 intent、预算、执行错误、admission duplicate、未知 outcome、Run 到 idle、构造校验。
- [x] 新增 `examples/proactive-driver` 离线示例与 README，输出 `driver.side_effects dispatcher=none`。

### Documentation

- [x] 更新 `docs/runtime-module-boundaries.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md` 与 `README.md`。
- [x] 运行 `openspec validate bounded-proactive-trigger-loop --strict`、`go test ./orchestration/proactivedriver/... -count=1`、`go run ./examples/proactive-driver`、`bash scripts/check-docs-consistency.sh`、`bash scripts/check-openspec-documentation-impact.sh`、`bash scripts/check-openspec-example-impact-declaration.sh` 并记录结果。

### Gate evidence

- `openspec validate bounded-proactive-trigger-loop --strict` → valid。
- `go test ./orchestration/proactivedriver/... -count=1` → ok。
- `go run ./examples/proactive-driver` → 输出 `outcome=executed`、`reason=no_affinity`、`dispatcher=none queue=none ledger=process_local`。
- `bash scripts/check-docs-consistency.sh` → passed。
- `bash scripts/check-openspec-documentation-impact.sh` → passed。
- `bash scripts/check-openspec-example-impact-declaration.sh` → passed。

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