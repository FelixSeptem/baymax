## Why

Baymax 的恢复只发生在 runner 安全点：`native_continuation.v1` 可以把已完成 tool outcome 与待执行调用一起持久化，恢复时不会重跑已完成调用。但当前只要工具返回 `PendingAction.Resumable=true`，runner 就会暂停并 checkpoint，并不校验工具是否真的声明了可恢复边界。对于流式工具、外部 job 这类长耗时工具，这等于让「payload 自称可恢复」替代「工具声明可恢复」：宿主无法判断某个工具在进程退出后能否安全重入，也无法确认暂停边界对应哪一次 effect。

Durable Harness 方案的「长耗时工具恢复」强调两点：工具必须显式声明可重入边界，未声明的能力不得推断为可恢复。Baymax 已具备 checkpoint → resume → 已完成 effect 不重跑的机制，缺的是入口处的能力协商与 fail-closed。

因此本提案只补齐协商层：工具通过可选接口声明可恢复边界，dispatcher 在结果边界校验，未声明时返回稳定 typed unsupported 且不产生 checkpoint。不新建工具执行队列或 effect 账本，不承诺 exactly-once。

## What Changes

- 在 `core/types` 新增 `ToolResumeSpec`、`ToolResumeMode`、可选接口 `ToolResumeDeclarer`、`NegotiateToolResume` 与稳定错误 `ErrToolResumeUnsupported`/`ErrToolResumeDeclaration`。
- `DynamicActionReference` additive 增加有界 `safe_point`/`effect_key` 字段；`effect_key` 仅作为宿主幂等提示，Baymax 不去重。
- `tool/local.Dispatcher` 在工具结果边界执行协商：`Resumable=true` 但工具未声明、声明非法或 safe point 未被覆盖时，将该工具调用转为 typed 失败（`reason_code=tool_resume_unsupported`），清除 pending action，不暂停、不 checkpoint。
- 复用既有 `persistNativePause` / `ResumeFromCheckpoint` 路径：已完成的 outcomes 继续注入，不会重跑；Run/Stream 走同一协商点。
- 更新受影响示例，使产生 resumable pending action 的工具显式声明 `ResumeSpec()`。
- 更新架构矩阵、contract test index、tool README、roadmap 与 README 阶段快照。

## Capabilities

### New Capabilities

- `long-running-tool-resume-capability-negotiation`: 定义工具可恢复能力协商契约：显式声明、结果边界 fail-closed 校验、有界引用字段与既有 checkpoint 复用。

### Modified Capabilities

- 无。既有 `dynamic_action_resume.v1` 与 `native_continuation.v1` 的结构和错误分类不变；本提案只新增工具侧能力声明与入口校验。

## Impact

- 代码：`core/types/tool_resume.go`（新增）、`core/types/dynamic_action_resume.go`（additive 字段）、`tool/local/registry.go`（结果边界协商）。
- 测试：`core/types/tool_resume_test.go`、`tool/local/registry_resume_test.go`、`core/runner/tool_resume_test.go`，以及既有 pause 测试的 fake tool 声明。
- 示例：`examples/dynamic-action-resume`、`examples/durable-continuation-restore`、`examples/host-resume-admission`、`examples/native-execution-events` 的工具显式声明。
- 配置/诊断：无新增配置键与诊断字段；失败通过既有 tool error classification 投影，detail 增加稳定 `reason_code`。
- 兼容性：opt-in。未产生 resumable pending action 的工具行为不变；此前依赖「payload 自证可恢复」而未声明能力的工具现在会 fail-closed，这是本提案的预期收紧。
- 风险：宿主自定义 dispatcher 绕过 `tool/local`。缓解：契约由导出的 `types.NegotiateToolResume` 表达，自定义 dispatcher 必须在 surfaced outcomes 前调用同一函数；文档明确该要求。
- 回滚：删除协商调用与新增类型即可恢复旧行为；无数据迁移。

## Example Impact Assessment

修改示例：`dynamic-action-resume`、`durable-continuation-restore`、`host-resume-admission`、`native-execution-events` 的工具需要实现 `ResumeSpec()`，示例路径与 marker 不变。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/runtime-harness-architecture.md`, `docs/mainline-contract-test-index.md`, `tool/local/README.md`, `examples/dynamic-action-resume/README.md`, `examples/durable-continuation-restore/README.md`
- 维护 owner：tool/runner maintainers
- 验证证据：`go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`, `bash scripts/check-docs-consistency.sh`, `openspec validate long-running-tool-resume-capability-negotiation`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-harness-architecture.md` | tool/runner maintainers | 2.7 矩阵新增长耗时工具恢复行与协商口径 |
| components | 修改文档 | `tool/local/README.md` | tool maintainers | 声明接口与 fail-closed 行为 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | tool/runner maintainers | 新增协商契约与测试/门禁索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段；复用既有 tool error classification 与 detail code |
| examples | 修改文档 | `examples/dynamic-action-resume/README.md`, `examples/durable-continuation-restore/README.md` | tool maintainers | 示例工具显式声明 ResumeSpec |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | tool/runner maintainers | 集成入口与契约测试索引 |
| best practices | 修改文档 | `tool/local/README.md` | tool maintainers | 未声明不得推断可恢复；effect_key 仅为宿主幂等提示 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | N 状态与范围 |