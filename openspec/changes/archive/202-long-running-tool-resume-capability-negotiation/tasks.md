## Implementation Tasks

### Contract and enforcement

- [x] 在 `core/types` 新增 `ToolResumeSpec`/`ToolResumeMode`/`ToolResumeDeclarer`/`NegotiateToolResume` 与稳定错误，校验模式、safe point 数量/长度/重复/空白。
- [x] 为 `DynamicActionReference` additive 增加有界 `safe_point`/`effect_key`，保持既有字段与 digest 语义不变。
- [x] 在 `tool/local.Dispatcher.invokeOne` 结果边界调用协商；失败时清除 pending action、写 `reason_code=tool_resume_unsupported` 并返回工具错误，不暂停、不 checkpoint。
- [x] 复用既有 `persistNativePause`/`ResumeFromCheckpoint` 路径，不新增队列、effect 账本或第二套恢复循环。

### Tests and examples

- [x] `core/types/tool_resume_test.go`：spec 校验、Supports、协商矩阵与引用字段边界。
- [x] `tool/local/registry_resume_test.go`：声明通过、未声明 fail-closed、safe point 不匹配、非 resumable 透传。
- [x] `core/runner/tool_resume_test.go`：未声明工具不产生 pause；既有 pause 测试的 fake tool 声明后保持通过。
- [x] 更新 `examples/dynamic-action-resume`、`examples/durable-continuation-restore`、`examples/host-resume-admission`、`examples/native-execution-events` 的工具声明。

### Documentation

- [x] 更新 `docs/runtime-harness-architecture.md` 2.7 矩阵，新增长耗时工具恢复行与协商口径。
- [x] 更新 `docs/mainline-contract-test-index.md`（协商契约、测试与门禁入口）。
- [x] 更新 `tool/local/README.md`、两个示例 README、`docs/development-roadmap.md` 与 `README.md` 阶段快照。
- [x] 运行 `openspec validate long-running-tool-resume-capability-negotiation --strict`、`go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`、`go build ./...`、`bash scripts/check-docs-consistency.sh`、`bash scripts/check-openspec-documentation-impact.sh`、`bash scripts/check-openspec-example-impact-declaration.sh` 并记录结果。

### Gate evidence (2026-11-26)

- `openspec validate long-running-tool-resume-capability-negotiation --strict`：valid。
- `go test ./core/types/... ./tool/local/... ./core/runner/... -count=1`：通过。
- `go build ./...`：通过。
- `bash scripts/check-docs-consistency.sh`：Docs consistency check passed。
- `bash scripts/check-openspec-documentation-impact.sh`：Documentation impact gate passed。
- `bash scripts/check-openspec-example-impact-declaration.sh`：passed。
- `git diff --check`：通过。

## Example Impact Assessment

修改示例：四个示例工具补 `ResumeSpec()`，示例路径、marker 与输出不变。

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