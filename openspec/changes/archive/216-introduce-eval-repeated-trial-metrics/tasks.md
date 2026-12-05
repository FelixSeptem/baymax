## Implementation Tasks

### Contract

- [x] 新增 `runtime/evalcontract/trial_metrics.go` 与 `eval_trial_metrics.v1` 类型。
- [x] 实现 `BuildTrialMetrics`：Pass@k、Pass^k、通过率、Wilson 区间、每成功成本与缺失证据语义。
- [x] 实现 `ComparePairedTrials`：McNemar 不一致对、连续性校正卡方、精确二项 p 值与方向判定。
- [x] 实现输入规范化、稳定错误码、排序与 SHA-256 digest。

### Tests

- [x] `Pass@k` / `Pass^k` 已知小样本与手算一致。
- [x] 观测不足 `k`、缺失 outcome、缺失成本保持 `insufficient-evidence` 且不输出数值。
- [x] 零成本与缺失成本可区分。
- [x] 乱序输入 digest 稳定；重复键、非法 outcome、负成本与溢出被拒绝。
- [x] Wilson 区间覆盖 0、1、中间值与非法参数。
- [x] McNemar 覆盖候选更优、baseline 更优、无差异、缺失配对、全一致与确定性。

### Documentation

- [x] 更新 `docs/evaluation-contract.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`。
- [x] 更新 `docs/development-roadmap.md`。

### Gate evidence

- [x] `go test ./runtime/evalcontract -count=1`。
- [x] `go test ./...`。
- [x] `go test -race ./...`。
- [x] `golangci-lint run --config .golangci.yml ./runtime/evalcontract/...`（0 issues）；全仓 `./...` 的 5 个既有问题位于未修改文件（`tool/local/registry_resume_test.go` gofmt、`host/facts_contract_test.go` 与 `tool/diagnosticsreplay/model_catalog_routing_admission_test.go` staticcheck），不属本提案。
- [x] `pwsh -File scripts/check-quality-gate.ps1`：已执行；本机 PowerShell profile 将 `GOROOT` 固定为 go1.26.8，嵌套 pwsh 步骤与 go.mod 的 go1.26.10 冲突。改用 `-NoProfile` 单独执行 docs/openspec/eval contract 门禁，并完成全量 `go test ./...` 与 `go test -race ./...`。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `openspec validate introduce-eval-repeated-trial-metrics --strict`。

## Example Impact Assessment

无需示例变更（附理由）：本提案只新增离线纯函数统计 API，不改变 `examples/agent-modes` 的运行时路径、配置键或预期标记。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/evaluation-contract.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：evaluation maintainers
- 验证证据：`go test ./runtime/evalcontract -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 明确重复试验统计仍属于离线只读评估边界 |
| components | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | `runtime/evalcontract` 新增公开 API 与职责说明 |
| configuration | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 说明本契约不新增运行时配置键或默认值 |
| contract/API | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | `eval_trial_metrics.v1` 类型、公式、错误码与 digest |
| diagnostics | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 结果由宿主消费，不写 RuntimeRecorder |
| examples | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 示例运行时路径与标记不受影响 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | integration owner | 登记测试入口与门禁验证命令 |
| best practices | 修改文档 | `docs/evaluation-contract.md` | evaluation maintainers | 缺失证据不得转为 0；零成本必须与缺失成本区分 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态与归档状态登记 |
