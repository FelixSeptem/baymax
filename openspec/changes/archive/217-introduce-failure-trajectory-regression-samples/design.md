## Context

`runtime/evalcontract` 已有 `ClassifyBadcase` 与 `CompareExperiments`，但 badcase 的输入需要宿主先拼好 `Correlation`、`CorpusItemID` 与 reproduction。失败轨迹的生产者在 runner/diagnostics 侧，二者之间没有只读、可去重的转换层。`tool/diagnosticsreplay` 已按能力拆分 fixture 解析器，适合承载该管道的 replay 验收。

## Decision

新增 `eval_regression_sample.v1` 纯函数契约：

- `BuildRegressionSamples(RegressionSampleInput) (RegressionSampleResult, error)`。
- 输入包含 `CorpusVersion`、可选的既有签名集合，以及有界的失败轨迹列表。
- 每条轨迹必须提供 `RunID`、`FailureClass`、`CorpusItemID`、`Reproduction`（URI 或 digest）、`ObservedDigest`；`StepID`、`TraceID`、`Attempts`、`FirstErrorAttribution`、`Evidence` 可选。
- 终态必须是失败类：`failed`、`aborted`、`timed_out`、`cancelled`/`canceled`、`rejected`、`denied`。成功终态不生成样本，返回 `rejected` 与 `not_failure`。
- 签名是稳定字段的 SHA-256：corpus item、失败分类、终态、观测 digest、reproduction 引用、first-error 引用（若存在）。证据引用排序后参与输出但不参与去重身份。
- `ID` 由签名派生为 `rs-<前 12 位 hex>`；输出按签名排序。
- 若签名已存在于 `ExistingSignatures` 或本批次更早出现，状态为 `duplicate` 与 `already_registered`/`duplicate_in_batch`，不生成 badcase 候选。
- 只有 `new` 样本生成 `BadcaseCandidate`，并显式保持 review-only；本契约不调用 `ClassifyBadcase`，也不写入任何语料。

`tool/diagnosticsreplay` 新增：

- `ParseRegressionSampleFixtureJSON`：使用 `json.Decoder.DisallowUnknownFields`，未知字段（例如原始正文）直接拒绝。
- `EvaluateRegressionSampleFixture`：调用 `BuildRegressionSamples`，比对期望的 `new`/`duplicate`/`rejected` 计数、签名顺序与拒绝原因。
- 期望不匹配时返回稳定分类 `regression_sample_fixture_drift`。

## Invariant

- 纯函数：无 I/O、无时钟、无随机数、无子进程、无模型调用。
- 不写入 corpus、badcase、experiment、RuntimeRecorder 或任何长期经验库。
- 同一输入（含轨迹乱序）产生相同排序结果与 digest。
- 原始正文、未知字段与只读证据体不会被接受或回显。
- 不改变既有 corpus/Badcase/experiment/continuity/first-error/candidate comparison/trial metrics 语义。

## Failure matrix

| 条件 | 错误码 |
| --- | --- |
| 版本/corpus 版本不匹配、列表为空或超限、必填字段缺失、reproduction 引用缺失 | `regression_sample_schema_drift` |
| 同一批次 `(run_id, step_id)` 重复 | `regression_sample_duplicate_trajectory` |
| first-error 引用与轨迹的 run/step/corpus item 不一致 | `regression_sample_first_error_drift` |
| 轨迹终态为成功 | 轨迹状态 `rejected`，原因 `not_failure` |
| 签名已登记或批次内重复 | 轨迹状态 `duplicate`，原因 `already_registered`/`duplicate_in_batch` |
| replay fixture 未知字段/JSON 非法 | `regression_sample_fixture_schema_drift` |
| replay 评估结果与期望不一致 | `regression_sample_fixture_drift` |

## Non-Goals

- 不执行轨迹重放、不验证失败是否可复现、不生成正式 badcase。
- 不自动提交 OpenSpec proposal 或修改 `openspec/changes`。
- 不做跨 run 的聚类、相似度检索或失败归因推断。
- 不新增配置键、CLI、示例或生产入口。

## Test Plan

- 三条轨迹：新样本、既有签名重复、成功终态拒绝；验证计数、签名、候选与 digest。
- 乱序输入与 digest 稳定性。
- 重复 `(run_id, step_id)`、first-error 漂移、缺失 reproduction/observed digest 被拒绝。
- replay fixture 正向通过；最终评分/签名/原因漂移返回精确分类。
- 未知字段（模拟原始正文）被 `DisallowUnknownFields` 拒绝。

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

## Risks / Mitigations

- 风险：候选被自动写入语料。缓解：只输出 review-only 候选，不调用任何写入或分类 API。
- 风险：同一失败重复登记。缓解：稳定签名 + 既有签名集合 + 批次内去重。
- 风险：证据体泄漏进样本。缓解：结构体只接受引用；replay 解析拒绝未知字段。
