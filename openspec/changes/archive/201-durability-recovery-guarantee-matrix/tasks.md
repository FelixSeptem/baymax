## Implementation Tasks

### Documentation matrix

- [x] 在 `docs/runtime-harness-architecture.md` 的 2.6 之后新增「2.7 持久性与恢复保证矩阵」，包含 owner、稳定身份、持久记录、claim/fencing、replay/游标、可恢复范围、明确不保证和权威证据八列。
- [x] 矩阵覆盖 runner native continuation、child/composer、team parallel/vote、workflow、mailbox、scheduler、source history、source coordination、instance registry、realtime cursor 与只读 replay 观察面，并链接各自权威文档。
- [x] 增加固定保证语义口径：连续性 ≠ 成功、at-least-once ≠ exactly-once、replay ≠ restore、checkpoint ≠ authorization、accepted/admitted ≠ committed。
- [x] 明确未列入矩阵的组合默认 unsupported，`cross_machine` 需要显式分布式协调器与独立锁 + CAS/fencing 证据。

### Roadmap and evidence

- [x] 更新 `docs/development-roadmap.md`：M 进入进行中，并在归档后迁移到已归档列表。
- [x] 运行 `openspec validate durability-recovery-guarantee-matrix`、`bash scripts/check-docs-consistency.sh`、`bash scripts/check-openspec-documentation-impact.sh`、`bash scripts/check-openspec-example-impact-declaration.sh` 并记录结果。

### Gate evidence (2026-11-26)

- `openspec validate durability-recovery-guarantee-matrix --strict`：valid。
- `bash scripts/check-docs-consistency.sh`：Docs consistency check passed（含 semantic labeling、roadmap status、documentation impact、status parity）。
- `bash scripts/check-openspec-documentation-impact.sh`：Documentation impact gate passed。
- `bash scripts/check-openspec-example-impact-declaration.sh`：passed。
- `git diff --check`：通过，无空白错误。
- 本提案无代码、配置、API 或示例变更，未新增单元测试；矩阵正确性由引用路径和既有 owner contract 的测试/gate 保证。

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