## Why

现有 Badcase 契约只能校验“已有 badcase 是否可复现”，缺少从失败轨迹生成回归样本的确定性入口。宿主拿到一次失败的 run/stream 轨迹后，需要手工拼装 corpus item、badcase、reproduction 与 first-error 引用，既容易漏证据，也容易重复登记同一失败。

本提案提供一个纯离线、只读的“失败轨迹 → 回归样本候选”管道：从结构化的失败轨迹事实生成稳定签名、去重，并输出仅供评审的 badcase 候选，不自动写入语料、不执行重放、不修改运行时。

## What Changes

- 新增 `runtime/evalcontract` 的 `eval_regression_sample.v1` 契约：`BuildRegressionSamples`。
- 输入为失败轨迹事实（run/step/trace、终态、失败分类、corpus item、reproduction 引用、观测 digest、attempts、可选 first-error 引用与证据引用）。
- 输出稳定签名、`new`/`duplicate`/`rejected` 状态、去重计数与 review-only 的 badcase 候选。
- 成功终态、缺失 reproduction/观测 digest、first-error 关联漂移与重复 `(run_id, step_id)` 按稳定分类拒绝。
- `tool/diagnosticsreplay` 新增 `eval_regression_sample.v1` fixture 解析与评估器，`DisallowUnknownFields` 拒绝原始正文/未知字段。
- 不新增运行时配置键，不修改 runner、config、RuntimeRecorder 或生产集成入口。

## Capabilities

### New Capabilities

- `evaluation-failure-trajectory-regression-samples`: 从失败轨迹生成可去重的回归样本候选，仅用于评审。

### Modified Capabilities

- 无。

## Impact

- 代码：新增 `runtime/evalcontract/regression_sample.go` 与 `tool/diagnosticsreplay/regression_sample.go`；无 I/O、无时钟、无随机数、无模型调用。
- 测试：纯函数单测 + replay fixture 正反向测试。
- 文档：更新评估契约、主线契约测试索引、路线图与 README 状态快照。
- 兼容性：新增 API；既有 corpus/Badcase/experiment/candidate comparison/trial metrics 行为不变。
- 风险：宿主把候选当作已入库 badcase。缓解：输出显式标记 review-only，且不自动调用任何写入口。
- 回滚：删除新增文件与文档段落即可；无持久化迁移。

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
