# 有界评估契约

Baymax 的有界 harness 候选比较是一份离线评估契约，不属于运行时执行或恢复能力。带版本的 `candidate_experiment.v1` manifest 绑定可复现的语料条目与 rubric、模型、权限与数据摘要、预算、离线网络策略、baseline、候选资产以及允许的资产范围。

候选准入会在探测证据可被选取之前，校验规范化相对路径、显式路径根、单资产与整体范围字节上限、语义化的候选身份，以及已声明的静态检查结果。即使没有任何候选具备可接受的探测证据，baseline 仍保持可选。相同 ID 的实验若配置或资产摘要发生变化，即属于身份漂移，不得合并。

选取在最终评分之前依据探测证据提交。选取输入不包含仅用于评分的数据。评分是独立的 `candidate_comparison.v1` 事实，并保留 `unscored`、`unavailable` 与 `insufficient-evidence`；缺失的评分永远不会被转换为零。报告保留彼此分离的质量、可靠性、契约、延迟与成本维度，并统计尝试、重试、缓存命中、模型调用、成本和未完成尝试。

`tool/diagnosticsreplay` 中的回放是对带版本证据的纯函数、有界归约。它不会调用 provider、工具、网络、生产执行或恢复 API。输出仅供评审：不得发布或激活候选资产，也不得改动 prompt、Skill、工具、策略、memory、配置、代码、测试、门禁或长期经验库。可复现的 owner 缺口必须通过单独评审的 OpenSpec change 处理。

验证：`pwsh -File scripts/check-candidate-comparison-contract.ps1`、`bash scripts/check-candidate-comparison-contract.sh` 和 `go test ./runtime/evalcontract ./tool/diagnosticsreplay -count=1`。

公开入口是 `runtime/evalcontract` 中的 `NormalizeCandidateExperiment`、`CompareCandidateIdentity`、`AdmitCandidateWithValidation`、`SelectCandidate` 与 `BuildCandidateComparison`。归一化返回 SHA-256 摘要，且不修改调用方拥有的切片。外部离线评估器探测候选项之前必须先完成准入；回放会重新校验候选身份、范围与已声明的静态校验结果。归一化后的允许路径即候选资产的写入范围。没有任何 API 会授予生产写入权限或执行探测。

`BuildCandidateComparison` 要求已准入的实验摘要、`network_verified=true`、`scoring_data_status=isolated`，以及非空的 `network_evidence_ref` / `scoring_isolation_evidence_ref`。实际出网与评分数据隔离由外部评估器负责；这些引用标识它保留的强制执行证据。归约器只检查已记录事实，从不打开这些引用，也不声称创建沙箱。缺失或未知的隔离状态会 fail-closed。当前仅支持离线网络策略。

已提交的选取必须具有正序号；最终评分必须具有更大的序号。这些序号描述同一实验内的评估阶段，并不表示原生 source 事件顺序。即使某候选具备更强的探测证据，baseline 仍可被保守地选中。探测质量与最终评分使用可为空的数值，因此真实的零可以区别于缺失证据。`available` 的最终评分要求数值与评分摘要；其他评分状态拒绝数值。

尝试证据使用 `(candidate_id, attempt, retry)`；省略的 run attempt 表示 attempt 1，retry 默认为 0。重复探测使用不同的 attempt，重试记录使用其因果重试序号。重复的 run key 或 ledger key 会 fail-closed。`attempt_total` 统计包含重试在内的 ledger 记录数；`retry_total` 统计重试序号为正的记录数，而不是对序号求和。`incomplete_total` 统计失败与未完成的 ledger 记录。结果在总量旁边保留 run 证据、逐 attempt ledger 和隔离证据引用。任何已记录 run 缺失 ledger 覆盖时，会产生无数值的 `insufficient-evidence` 成本维度；已记录的总量仍属部分统计。显式的失败/未完成尝试若成本已计入，仍保持可见，不会抹去已经发生的成本。负值或溢出的成本统计会被拒绝。

fixture 覆盖按版本存放于 `tool/diagnosticsreplay/testdata/candidate_comparison_*.v1.json`：成功、身份漂移、范围拒绝、隔离不可用、评分不可用、成本不完整和 baseline 被选中。成功 fixture 断言全部五个结果维度与统计总量；错误 fixture 要求精确且非空的分类。测试还覆盖重复回放的幂等性、选取/评分顺序、故意制造的输出漂移，以及独立于新 fixture 命名空间的既有 `evaluation_contract.v1` 遗留载荷。PowerShell 门禁接受 `-FixturePath <path>`，shell 门禁接受首个参数为 fixture 路径，从而可以用故意的漂移演示非零退出。

质量与延迟求和遇到整数溢出或下溢时，以 `candidate_evidence_unavailable` 拒绝。同一 attempt 的 run 与 ledger 记录必须在执行状态上一致；矛盾会返回 `candidate_cost_ledger_drift`。仅有 ledger 的 attempt 对没有探测证据的执行而言仍是有效统计。

稳定的拒绝分类包括 `candidate_experiment_malformed`、`candidate_experiment_identity_drift`、`candidate_asset_scope_rejected`、`candidate_isolation_unavailable`、`candidate_evidence_unavailable`、`candidate_selection_drift`、`candidate_scoring_order_drift`、`candidate_cost_ledger_drift`、`candidate_run_conflict`、`candidate_comparison_version_drift` 和 `candidate_network_policy_unsupported`。回放期望不匹配时返回 `candidate_comparison_non_actionable`，或针对结果维度/统计不匹配返回相应的证据/成本分类。

不改变任何运行时配置键、默认值、热更新行为、RuntimeRecorder schema、CLI 或生产集成入口。Example Impact Assessment：无需示例变更（附理由）；现有 agent-mode 运行时路径与预期标记不受影响。回滚会移除候选比较 API、fixture 与门禁接线，同时保留既有 corpus、Badcase 与实验回放行为。
