## Implementation Tasks

### Semantic decision

- [x] 新增 `docs/multi-thread-session-parallel-semantics.md`：冻结 thread = 因果 Run 链、session 单 active Run、并行 thread unsupported。
- [x] 以表格固化 8 项现状证据（active Run、steering、follow-up、checkpoint、cursor、terminal、teams、thread routing），全部指向既有 owner 代码。
- [x] 给出反向决策（thread = 并行执行单元）在 runtime input、checkpoint key、event cursor、terminal arbiter 及连带面的影响清单。
- [x] 给出重开决策的负向用例门槛：不得共享 pending slot / follow-up / terminal / cursor / checkpoint；不得用 teams 冒充 session thread。

### Documentation

- [x] 更新 `docs/README.md` 组件入口、`README.md` 阶段快照与 `docs/development-roadmap.md` 的 P 项状态。
- [x] 运行 `openspec validate multi-thread-session-parallel-semantics --strict`、`bash scripts/check-docs-consistency.sh`、`bash scripts/check-openspec-documentation-impact.sh`、`bash scripts/check-openspec-example-impact-declaration.sh` 并记录结果。

### Gate evidence (2026-11-26)

- `openspec validate multi-thread-session-parallel-semantics --strict`：valid。
- `bash scripts/check-docs-consistency.sh`：Docs consistency check passed。
- `bash scripts/check-openspec-documentation-impact.sh`：Documentation impact gate passed。
- `bash scripts/check-openspec-example-impact-declaration.sh`：passed。

## Example Impact Assessment

无需示例变更（附理由）：本提案是纯语义决策，不新增运行时能力、配置或契约实现；现有 `examples/team-*` 与 session follow-up 示例已分别表达「orchestration 层并行」和「会话内顺序续写」。若新增「并行 thread」示例，会与 unsupported 声明冲突并误导读者。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/multi-thread-session-parallel-semantics.md`, `docs/README.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：runtime maintainers
- 验证证据：`bash scripts/check-docs-consistency.sh`, `bash scripts/check-openspec-documentation-impact.sh`, `bash scripts/check-openspec-example-impact-declaration.sh`, `openspec validate multi-thread-session-parallel-semantics --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 冻结 thread 语义与 session active Run 契约，附 8 项 owner 证据 |
| components | 无需文档变更（附理由） | — | runtime maintainers | 理由：无新增包、组件或依赖方向变化 |
| configuration | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增配置键、默认值或校验规则 |
| contract/API | 修改文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 明确未新增 API，只冻结 thread 的解释边界与 unsupported 声明 |
| diagnostics | 无需文档变更（附理由） | — | runtime maintainers | 理由：不新增诊断字段、事件或 writer |
| examples | 无需文档变更（附理由） | — | runtime maintainers | 理由：纯语义决策，新增并行 thread 示例会误导为已支持 |
| CLI/integration | 无需文档变更（附理由） | — | runtime maintainers | 理由：无 CLI、配置或 integration 入口变化 |
| best practices | 新增文档 | `docs/multi-thread-session-parallel-semantics.md` | runtime maintainers | 宿主指引：并行用 teams 或独立 session，因果续写用 follow-up |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | P 项状态、范围与重开条件 |