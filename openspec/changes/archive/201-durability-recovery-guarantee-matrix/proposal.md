## Why

Baymax 的持久性、恢复和重放能力已经分散在多个 source owner 中：runner 的 `native_continuation.v1`、child/composer、team、workflow、mailbox、scheduler、source history、coordination 和 instance registry 各自声明自己的 identity、持久记录、claim/fencing 与部署边界。宿主在判断「某个执行形态能否恢复、由谁保证、在哪个部署 profile 下成立」时，必须逐个阅读 owner README，容易把 package、DTO、示例或只读 replay 的存在误当成 restore 能力。

对 Durable Harness / Always-on Agent 方案的架构审阅进一步暴露了这个缺口：该方案把稳定身份、持久检查点、租约/Fencing 作为基础，并明确 Durable 层只保证「任务连续性」而不保证业务成功。Baymax 已经具备这些基础能力，但缺少一个与文章同等清晰的单一对照入口，导致同一组规则在文档、roadmap 和 owner README 中重复表述且可能漂移。

现在归档 200 已引入 Redis 跨实例协调，部署 profile 从同机扩展到可选 cross-machine，宿主更需要一页能区分「同机单写」「cross-machine 协调」「明确 unsupported」的权威矩阵。因此先做纯文档治理，不改变任何运行时语义。

## What Changes

- 新增 `durability-recovery-guarantee-matrix` 文档契约：在 `docs/runtime-harness-architecture.md` 增加「持久性与恢复保证矩阵」，按 owner 汇总稳定身份、持久记录、claim/fencing、replay/游标、可恢复范围、明确不保证项和权威证据路径。
- 增加固定保证语义口径：连续性 ≠ 成功、at-least-once ≠ exactly-once、replay ≠ restore、checkpoint ≠ authorization、accepted/admitted ≠ committed。
- 明确未列入矩阵的组合默认 unsupported；任何能力必须按 `execution form × pause reason × owner store` 分别证明，不得从 package、DTO、示例或 replay 推断。
- 不新增或修改运行时行为、配置键、诊断字段、公开 API、示例、gate 逻辑或依赖。
- 更新 `docs/development-roadmap.md` 的 M 状态。

## Capabilities

### New Capabilities

- `durability-recovery-guarantee-matrix`: 统一描述 Baymax 各 source owner 的持久性、fencing、replay 与恢复保证，并链接既有权威 contract 的文档契约。

### Modified Capabilities

- 无。本提案只汇总既有 contract，不改变任何 owner 的支持范围或失败分类。

## Impact

- 文档：
  - `docs/runtime-harness-architecture.md`（新增 2.7 保证矩阵与语义口径）
  - `docs/development-roadmap.md`（M 状态）
- 代码/配置/诊断/API：无变更。
- 兼容性：默认行为、部署范围、错误分类和示例输出完全不变。
- 风险：矩阵与 owner contract 漂移。缓解：矩阵只链接 owner 权威文档，不复制错误分类和测试细节；`check-docs-consistency` 继续校验文档基线。

## Example Impact Assessment

无需示例变更（附理由）：本提案只新增既有 contract 的文档汇总入口，不改变任何示例的运行路径、marker 或输出。

## Public Semantic Documentation Commitment

- 对外语义变化：否
- 文档同步状态：无需同步（附理由）：只新增既有 contract 的汇总入口，未改变运行时行为、API、配置、诊断或支持边界。
- 维护文档：`docs/runtime-harness-architecture.md`, `docs/development-roadmap.md`
- 维护 owner：documentation maintainers
- 验证证据：`bash scripts/check-docs-consistency.sh`, `openspec validate durability-recovery-guarantee-matrix`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-harness-architecture.md` | documentation maintainers | 新增 2.7 持久性与恢复保证矩阵 |
| components | 无需文档变更（附理由） | — | documentation maintainers | 理由：各 owner README 已是权威来源，矩阵只链接不复制 |
| configuration | 无需文档变更（附理由） | — | documentation maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 无需文档变更（附理由） | — | documentation maintainers | 理由：不新增或修改 DTO、API 或 contract |
| diagnostics | 无需文档变更（附理由） | — | documentation maintainers | 理由：不新增诊断字段或写入路径 |
| examples | 无需文档变更（附理由） | — | documentation maintainers | 理由：不改变示例路径、marker 或输出 |
| CLI/integration | 无需文档变更（附理由） | — | documentation maintainers | 理由：不新增 CLI 或集成入口 |
| best practices | 修改文档 | `docs/runtime-harness-architecture.md` | documentation maintainers | 新增连续性、幂等、replay 与授权的语义口径 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | M 状态与范围 |