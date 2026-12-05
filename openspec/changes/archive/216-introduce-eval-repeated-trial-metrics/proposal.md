## Why

现有 `runtime/evalcontract` 的 corpus、Badcase、experiment 与 candidate comparison 都以“一次运行、一个成功率”为中心。单次评估无法区分“稳定通过”和“偶然通过”，也无法在 baseline 与候选之间做配对显著性判断；缺失的证据容易被当成 0 分，从而把“没跑到”误判成“失败”。

AI Agent 书中的任务级评估强调重复试验分布：Pass@k、Pass^k、置信区间、配对比较与每成功任务成本。Baymax 当前缺少这层纯离线统计能力，宿主只能各自实现，且容易在缺失证据与零成本上产生语义漂移。

## What Changes

- 在 `runtime/evalcontract` 新增 `eval_trial_metrics.v1` 纯函数契约，输入为带重复次数与可选单次成本的 trial 观测。
- 计算逐条目与宏平均的 `Pass@k`、`Pass^k`、整体通过率、Wilson 置信区间、每成功试验成本，并保留缺失证据计数。
- 新增 `ComparePairedTrials`：按 `(item_id, trial)` 配对 baseline 与候选，输出 McNemar 不一致对计数、连续性校正卡方、精确二项 p 值与方向判定。
- 缺失结果、缺失成本与不足 k 次观测一律保持 `insufficient-evidence`，不转换为 0 或 1。
- 不新增运行时配置键，不修改 runner、config、RuntimeRecorder 或生产集成入口。

## Capabilities

### New Capabilities

- `evaluation-repeated-trial-metrics`: 版本化的重复试验统计契约，提供 Pass@k、Pass^k、Wilson 区间、McNemar 配对比较与每成功成本。

### Modified Capabilities

- 无。

## Impact

- 代码：新增 `runtime/evalcontract/trial_metrics.go` 纯函数实现；无 I/O、无时钟、无随机数、无模型调用。
- 测试：`runtime/evalcontract/trial_metrics_test.go` 覆盖组合公式、缺失证据、零成本区分、确定性、溢出与配对比较。
- 文档：更新评估契约、主线契约测试索引与路线图。
- 兼容性：新增 API；既有 corpus/Badcase/experiment/candidate comparison 行为不变。
- 风险：宿主可能把宏平均当作语料总体推断。缓解：文档明确这是对已观测条目的宏平均，并要求同时读取覆盖计数与状态。
- 回滚：删除新增文件与文档段落即可；无持久化迁移。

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
