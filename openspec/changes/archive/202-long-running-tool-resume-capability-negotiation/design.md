## Design

### Owner and scope

`core/types` 拥有协商契约（模式、边界声明、错误与有界字段），`tool/local` 在工具结果边界执行校验，`core/runner` 继续拥有 checkpoint、resume 与 terminal 语义。本提案不新增运行时 owner，也不修改 `persistNativePause`、`ResumeFromCheckpoint`、`native_continuation.v1` 或 `dynamic_action_resume.v1` 的行为。

不新建工具执行队列、effect 账本或第二套恢复循环；不把 `effect_key` 变成 runner 去重键。

### Contract

```go
type ToolResumeMode string

const (
    ToolResumeModeUnspecified ToolResumeMode = ""
    ToolResumeModeCheckpoint  ToolResumeMode = "checkpoint"
)

type ToolResumeSpec struct {
    Mode       ToolResumeMode
    SafePoints []string // 空表示整次调用边界；非空时必须覆盖引用中的 SafePoint
}

type ToolResumeDeclarer interface {
    ResumeSpec() ToolResumeSpec
}
```

- 工具不实现 `ToolResumeDeclarer` → 未声明，保持非可恢复。
- 实现但 `Mode != checkpoint`、safe point 超限/重复/含空白 → 声明非法。
- `NegotiateToolResume(tool, result)`：只在 `PendingAction.Resumable == true` 时校验；未声明或 safe point 不匹配返回 wrapped `ErrToolResumeUnsupported`；声明非法返回 wrapped `ErrToolResumeDeclaration`。

### Enforcement point

`tool/local.Dispatcher.invokeOne` 在 `invokeWithPanicRecovery` 成功后、写入 outcome 之前调用 `types.NegotiateToolResume`。失败时：

1. 清除 pending action（不进入 outcome）。
2. 用既有 `failedOutcome` 产生 `Class=ErrTool` 的失败结果，detail 写 `reason_code=tool_resume_unsupported`。
3. 写入 lifecycle/tool diagnostics 后返回，runner 因而不会暂停或 checkpoint。

这样 fail-closed 发生在「结果边界」，早于 `dynamicActionFromOutcomes`，不会留下半持久化 checkpoint。

### Reference fields

`DynamicActionReference` 新增 `SafePoint` 与 `EffectKey`（`omitempty`），沿用既有字节上限校验：

- `SafePoint` ≤ 128 bytes，命名声明的边界；空表示整次调用边界。
- `EffectKey` ≤ 256 bytes，宿主幂等提示；Baymax 不解释、不去重、不持久化账本。
- 两者均 trim；非法值使 `Validate()` 失败。

### Reuse of existing checkpoint path

声明通过后行为与现状完全一致：runner 在安全点暂停，`persistNativePause` 持久化 outcomes 与 pending calls；恢复时 `ResumeFromCheckpoint` 注入已完成 outcomes，只重放 pending calls。因此「已完成 effect 不重跑」由既有材料复用保证，本提案不新增机制。

Run/Stream 在同一 dispatch 结果边界协商，语义等价。

### Custom dispatcher requirement

`types.NegotiateToolResume` 是导出函数。宿主若自定义 `types.ToolDispatcher`（不经 `tool/local`），必须在 surfaced outcomes 前对每个 result 调用同一函数；否则视为未实现 `long-running-tool-resume-capability-negotiation`。文档明确该要求，Baymax 不提供隐式包装。

### Compatibility and fail-closed boundary

- 未产生 `Resumable=true` pending action 的工具：零行为变化。
- 此前未声明却返回 `Resumable=true` 的工具：现在得到 typed tool error，不暂停。这是预期收紧。
- 严格性保持：payload 自证不等同能力声明；checkpoint 不等同授权或业务成功；不承诺 exactly-once。

### Testing

- `core/types/tool_resume_test.go`：spec 合法/非法、Supports、协商矩阵（未声明、非法声明、safe point 不匹配、非 resumable 透传）、字段边界。
- `tool/local/registry_resume_test.go`：声明通过；未声明 fail-closed 且 pending action 被清除；未声明 safe point fail-closed；非 resumable 透传。
- `core/runner/tool_resume_test.go`：未声明工具在 Run 中不产生 pause，模型收到 typed tool error；既有 pause 测试的 fake tool 声明后保持通过。
- 既有 `native_continuation_process_test.go` 继续证明已完成 tool 不重跑与 Run/Stream 一致。

### Evidence commands

- `go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`
- `go build ./...`
- `bash scripts/check-docs-consistency.sh`
- `bash scripts/check-openspec-documentation-impact.sh`
- `bash scripts/check-openspec-example-impact-declaration.sh`
- `openspec validate long-running-tool-resume-capability-negotiation --strict`

## Example Impact Assessment

修改示例：四个示例的工具补 `ResumeSpec()`，示例运行路径、marker 与输出不变。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/development-roadmap.md`, `docs/runtime-harness-architecture.md`, `docs/mainline-contract-test-index.md`, `tool/local/README.md`, `examples/dynamic-action-resume/README.md`, `examples/durable-continuation-restore/README.md`
- 维护 owner：tool/runner maintainers
- 验证证据：`go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`, `bash scripts/check-docs-consistency.sh`, `openspec validate long-running-tool-resume-capability-negotiation`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-harness-architecture.md` | tool/runner maintainers | 2.7 矩阵长耗时工具行与协商口径 |
| components | 修改文档 | `tool/local/README.md` | tool maintainers | 声明接口、fail-closed 与 custom dispatcher 要求 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | tool/runner maintainers | 协商契约与测试/门禁索引 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：复用既有 tool error classification 与稳定 detail code |
| examples | 修改文档 | `examples/dynamic-action-resume/README.md`, `examples/durable-continuation-restore/README.md` | tool maintainers | 示例工具显式声明 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | tool/runner maintainers | 集成入口与契约测试索引 |
| best practices | 修改文档 | `tool/local/README.md` | tool maintainers | 未声明不得推断可恢复；不承诺 exactly-once |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | N 状态与范围 |

## Risks and rollback

- 风险：宿主自定义 dispatcher 未接入协商。缓解：导出 `NegotiateToolResume`，文档明确要求，contract index 记录断言入口。
- 风险：把 `effect_key` 误读为 exactly-once。缓解：文档与 spec 固化「仅宿主幂等提示」。
- 风险：既有工具依赖 payload 自证。缓解：本仓全部示例/测试显式声明；宿主工具需补声明，否则 fail-closed 并返回稳定 reason_code。
- 回滚：移除 `invokeOne` 中的协商调用与新增类型即可；无持久化格式变更，既有 checkpoint 仍可读。