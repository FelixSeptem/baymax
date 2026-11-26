## Design

### Owner and scope

`docs/runtime-harness-architecture.md` 是运行时 Harness 的 canonical 总览入口，本提案只扩展它的状态表面章节，不新建平行架构叙述。矩阵中的每一行对应一个既有 source owner，细节、错误分类、测试和 gate 仍由该 owner 的 README/spec 维护。

本提案不新增运行时 owner，也不改变 `core/runner`、`core/checkpoint`、`core/history`、`orchestration/mailbox`、`orchestration/scheduler`、`orchestration/teams`、`orchestration/composer`、`orchestration/workflow`、`core/sourcecoordination` 或 `orchestration/instanceregistry` 的任何行为。

### Matrix schema

矩阵固定为下表列，缺少任一列视为文档不完整：

| 列 | 含义 |
| --- | --- |
| 能力 / owner | execution form 与 owning package；一行只表达一个 source owner |
| 稳定身份 | 恢复、幂等或路由所依赖的 identity 与版本/digest |
| 持久记录 | 持久化载体与可声明的 durability profile |
| Claim / Fencing | 原子认领、lease、fence、generation 或 CAS 规则 |
| Replay / 游标 | 可读取的历史、cursor、retention 与只读边界 |
| 可恢复范围 | 已验证的 pause reason 与部署 profile |
| 明确不保证 | unsupported 组合、业务提交与跨机器边界 |
| 权威证据 | owner README/spec 与 gate 索引路径 |

### Content rules

1. 矩阵只写结论，不复制 owner 的错误分类表、字段上限或测试步骤；需要细节时链接权威文档。
2. 未列入矩阵的 `execution form × pause reason × owner store` 组合默认 unsupported，必须返回 typed `unsupported_capability` 或 `recovery-required`。
3. `cross_machine` 只有在显式配置分布式协调器、连通性可验证且存在独立锁 + CAS/fencing 证据时才可声明；Memory/File 默认仍为同机单写、顺序重开。
4. 只读 replay 不得被描述为 restore；mailbox lifecycle continuation 不得被描述为 handler execution safe point；scheduler/mailbox 投递不得被描述为业务提交。
5. 新增或修改 owner 能力时，必须在同一 PR 更新矩阵对应行和权威证据链接。

### Fixed guarantee vocabulary

矩阵配套固定口径，避免不同 owner 用词漂移：

- 连续性 ≠ 成功：restore 只续执行，不证明业务 effect 已提交。
- at-least-once ≠ exactly-once：mailbox、scheduler、outbox 都保留重复可能，宿主负责 effect CAS/幂等。
- replay ≠ restore：history replay 只读，不能触发 Run/Stream/retry/resume/ack/nack/tool/model。
- checkpoint ≠ authorization：恢复前必须重新校验当前 authority、revision、scope 与 effect binding。
- accepted / admitted ≠ committed：admission 只表示受理，终态和业务提交由各自 owner/宿主表达。

### Placement

在 `docs/runtime-harness-architecture.md` 的「2.6 宿主边界与来源所有权」之后新增「2.7 持久性与恢复保证矩阵」，并在「3. 契约与门禁映射」之前结束。这样读者先理解宿主边界，再看到跨 owner 的保证对照。

### Testing and evidence

- 文档结构：`bash scripts/check-docs-consistency.sh` 必须通过。
- OpenSpec：`openspec validate durability-recovery-guarantee-matrix` 必须为 valid。
- 文档影响：`bash scripts/check-openspec-documentation-impact.sh` 与 `bash scripts/check-openspec-example-impact-declaration.sh` 必须通过。
- 不新增单元测试：本提案没有代码、配置、API 或示例行为变更；矩阵正确性由引用路径和 owner contract 的既有测试/gate 保证。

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

## Risks and rollback

- 风险：矩阵与 owner contract 漂移。缓解：只写结论并链接 owner 文档；owner 变更时同一 PR 更新矩阵。
- 风险：阅读者把矩阵当成新的能力声明。缓解：矩阵不改变 `Supported` 判定，未列入组合默认 unsupported，并显式保留 fail-closed 口径。
- 回滚：删除 2.7 章节并恢复 roadmap M 状态即可；不涉及代码、配置或数据迁移。