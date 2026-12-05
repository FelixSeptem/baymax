## Implementation Tasks

### Contract

- [x] 新增 `runtime/evalcontract/regression_sample.go` 与 `eval_regression_sample.v1` 类型。
- [x] 实现 `BuildRegressionSamples`：签名、去重、review-only badcase 候选与稳定错误码。
- [x] 新增 `tool/diagnosticsreplay/regression_sample.go` fixture 解析与评估器。
- [x] 新增 `tool/diagnosticsreplay/testdata/eval_regression_sample.v1.json`。

### Tests

- [x] 新样本、既有签名重复、成功终态拒绝的计数与候选断言。
- [x] 乱序输入 digest 稳定。
- [x] 重复 `(run_id, step_id)`、first-error 漂移、缺失 reproduction/observed digest 被拒绝。
- [x] replay fixture 正向通过、签名/计数/原因漂移返回精确分类。
- [x] 未知字段（原始正文）被拒绝。

### Documentation

- [x] 更新 `docs/evaluation-contract.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`。
- [x] 更新 `docs/development-roadmap.md` 与 `README.md`。

### Gate evidence

- [x] `go test ./runtime/evalcontract ./tool/diagnosticsreplay -run RegressionSample -count=1`。
- [x] `go test ./...`。
- [x] `go test -race ./...`。
- [x] `golangci-lint run --config .golangci.yml ./runtime/evalcontract/... ./tool/diagnosticsreplay/...`：新增文件 0 issues；`tool/diagnosticsreplay/model_catalog_routing_admission_test.go` 的 2 个既有 SA5011 不属本提案。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `openspec validate introduce-failure-trajectory-regression-samples --strict`。

## Example Impact Assessment

无需示例变更（附理由）：本提案只新增离线纯函数回归样本管道，不改变 `examples/agent-modes` 的运行时路径、配置键或预期标记。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/evaluation-contract.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：evaluation maintainers
- 验证证据：`go test ./runtime/evalcontract ./tool/diagnosticsreplay -run RegressionSample -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 明确回归样本管道属于离线只读评估边界 |
| components | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | `runtime/evalcontract` 与 replay 新增职责说明 |
| configuration | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 说明不新增运行时配置键或默认值 |
| contract/API | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | `eval_regression_sample.v1` 类型、错误码与 digest |
| diagnostics | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 结果由宿主消费，不写 RuntimeRecorder |
| examples | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 示例运行时路径与标记不受影响 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | integration owner | 登记测试入口与验证命令 |
| best practices | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 候选必须人工评审后才可写入语料 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态与归档状态登记 |
