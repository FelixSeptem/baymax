## Context

`runtime/evalcontract` 已经拥有 corpus/badcase、experiment 聚合、continuity、first-error attribution 与 candidate comparison。它们都消费“已聚合”的成功/总数或单次对照事实，没有对重复试验分布建模。书中任务级评估的关键不是再加一个成功率，而是：

1. 同一任务重复运行，用分布而不是单点判断稳定性。
2. 明确区分“未观测”与“失败”，不允许把缺失证据折成 0。
3. 用配对比较而不是比较两个独立总体均值来降低方差。
4. 把成本归一到“每成功任务”，避免只追求成功率而忽略代价。

## Decision

新增 `runtime/evalcontract/trial_metrics.go`，公开三个纯函数：

- `BuildTrialMetrics(TrialMetricsInput) (TrialMetricsResult, error)`
- `ComparePairedTrials(PairedTrialInput) (McNemarResult, error)`
- `WilsonInterval(successes, total int, z float64) (ConfidenceInterval, error)`

### 输入与规范化

- `TrialMetricsInput.Version` 缺省为 `eval_trial_metrics.v1`，显式提供时必须完全匹配。
- `ExperimentID` 必填；`K` 缺省为 1，范围 `1..1000`；`Z` 缺省为 1.96，必须有限且为正。
- 每条 trial 使用 `(item_id, trial)` 作为唯一键，`trial` 从 1 开始；重复键 fail-closed。
- `outcome` 只允许 `pass`、`fail`、`missing`。
- `cost_micros` 使用可空整数：缺失是 `nil`，真实零成本是 `0`；负值拒绝。
- 条目数与 trial 数有上限，防止无界输入；所有输出按 `(item_id, trial)` 排序后计算 digest。

### 公式

对单条目已观测 `n` 次、成功 `c` 次：

- `Pass@k = 1 - C(n-c, k) / C(n, k)`，当 `n >= k`。
- `Pass^k = C(c, k) / C(n, k)`，当 `n >= k`。
- 组合数用 `math.Lgamma` 在对数域计算，避免大阶乘溢出；结果截断到 `[0,1]`。
- 整体 `Pass@k` / `Pass^k` 为条目宏平均；只有所有条目都满足 `n >= k` 时才标记 `available`，否则整体 `insufficient-evidence` 且不输出数值。

整体通过率为 `passed / observed`（`missing` 不计入分母），并给出 Wilson 区间：

`p_hat = x/n`，`denominator = 1 + z^2/n`，中心与半宽按标准 Wilson 公式计算，最后截断到 `[0,1]`。

### 缺失证据语义

- 缺少 outcome 记为 `missing_trials`，不进入通过率分母，也不当作失败。
- 某条目观测次数不足 `k` 时，该条目 `Pass@k` / `Pass^k` 为 `nil`，状态 `insufficient-evidence`。
- 任一 trial 缺少成本时，成本维度整体 `insufficient-evidence`，`cost_per_success_micros` 为 `nil`；已记录成本仍以 `total_micros` 与 `missing_costs` 呈现部分事实。
- 成功数为 0 时每成功成本无定义，保持 `insufficient-evidence`，不输出 0。
- 所有 trial 都缺成本时不输出 `total_micros`；所有成本都是 0 时输出 `total_micros=0` 且 `cost_per_success_micros=0`，两者可区分。

### 配对比较

- `ComparePairedTrials` 按 `(item_id, trial)` 配对 baseline 与候选。
- 统计 `concordant_pass`、`concordant_fail`、`baseline_only`（baseline 通过、候选失败）、`candidate_only`（baseline 失败、候选通过）与 `missing`。
- 任一配对包含 `missing` 时整体 `insufficient-evidence`；不把缺失配对计入不一致对。
- 连续性校正卡方：`(|b-c|-1)^2 / (b+c)`，当 `|b-c| <= 1` 时为 0。
- 精确双侧二项 p 值：`p = min(1, 2 * sum_{i=0}^{min(b,c)} C(b+c,i) * 0.5^(b+c))`。
- `alpha` 缺省 0.05，必须在 `(0,1)`。`p < alpha` 时按 `b`/`c` 方向输出 `baseline_better` 或 `candidate_better`，否则 `no_difference`。

## Invariant

- 纯函数：无 I/O、无时钟、无随机数、无子进程、无模型调用。
- 只消费调用方提供的离线证据，不发布候选、不激活资产、不写 RuntimeRecorder。
- 同一输入（含乱序输入）产生相同的排序结果与 SHA-256 digest。
- 缺失与零值始终保持可区分；任何缺失证据都不被转换为数值 0。
- 不改变既有 corpus、Badcase、experiment、continuity、first-error、candidate comparison 语义。

## Failure matrix

| 条件 | 错误码 |
| --- | --- |
| 版本不匹配、实验 ID 为空、K/Z/alpha 越界、未知 outcome、trial 序号非法、超出上限 | `trial_metrics_schema_drift` |
| `(item_id, trial)` 重复 | `trial_metrics_duplicate_trial` |
| 成本为负或累加溢出 | `trial_metrics_cost_invalid` / `trial_metrics_arithmetic_overflow` |
| 配对输入重复或非配对结果字段非法 | `trial_metrics_schema_drift` |
| 输入只有 missing outcome 或无任何配对 | `trial_metrics_evidence_missing` |

## Non-Goals

- 不执行评估、不调用 provider、不生成或修改语料。
- 不替代 candidate comparison 的准入、选择与评分顺序。
- 不做跨语料外推、显著性多重比较校正或顺序检验。
- 不新增配置键、CLI、示例或生产入口。

## Test Plan

- `Pass@k` / `Pass^k` 在已知小样本上与手算值一致。
- 条目观测不足 `k` 时整体与条目均为 `insufficient-evidence`，数值为 `nil`。
- 缺失 outcome 不计入分母；缺失成本使成本维度不可用；零成本可输出 0。
- 乱序输入结果与 digest 稳定；重复键、非法 outcome、负成本与溢出被拒绝。
- Wilson 区间覆盖成功率为 0、1 与中间值，并拒绝非法参数。
- McNemar 覆盖候选更优、baseline 更优、无差异、缺失配对、全一致与确定性。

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

## Risks / Mitigations

- 风险：宿主把宏平均当作总体无偏估计。缓解：文档要求同时读取覆盖计数与状态，并说明其适用范围。
- 风险：宿主忽略 `insufficient-evidence`。缓解：缺失时数值字段为 `nil`，强制调用方显式处理。
- 风险：与 candidate comparison 的成本统计重复。缓解：本契约只做 trial 级成本归一，不替代候选准入与评分证据。
