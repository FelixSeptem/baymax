## Why

`skill/loader` 目前只支持 `agents_md|folder|hybrid` 发现模式加显式 `roots`：每次 `Discover` 只读取给定根目录的 `AGENTS.md`，没有「全局 → 父目录逐级向上 → 当前目录」的就近分层加载语义。宿主想表达“组织级默认技能 + 项目级补充技能 + 当前目录覆盖技能”时，只能自行拼接多个 roots，且无法声明越具体越优先的合并顺序。

本提案在同一 skill discovery 域内新增 **opt-in** 的分层发现：默认关闭，关闭时行为与现状逐字节一致；开启后按“全局 → 外层祖先 → 内层祖先 → 当前目录”的顺序合并，同一技能名以更具体的层为准，并受显式层数预算约束。

## What Changes

- `runtime/config` 新增 skill discovery 字段：
  - `runtime.skill.discovery.ancestor_layers`（bool，默认 `false`）
  - `runtime.skill.discovery.max_layer_depth`（int，默认 `8`，允许 `0..32`，`0` 视为默认）
  - `runtime.skill.discovery.global_root`（string，默认空；非空时必须是可读绝对目录）
- `skill/loader`：
  - 新增 `resolveLayeredDiscoveryRoots`：全局根 → 每个 root 的祖先（由外到内，受 `max_layer_depth` 约束）→ root 自身，按大小写不敏感去重。
  - 新增 `discoverLayeredByMode`：逐层发现，层内保持既有 first-wins，跨层以更具体的层覆盖同名技能；输出按 name/path 稳定排序。
  - `skill.discovered` 事件新增 additive 字段 `ancestor_layers` 与 `layer_count`。
- 失败语义：`global_root` 不可读/不是目录时 fail-fast，错误前缀固定为 `runtime.skill.discovery.global_root`；`max_layer_depth` 超界由配置校验拒绝。
- 文档同步：`docs/runtime-config-diagnostics.md`、`skill/loader/README.md`、`docs/components/skills.md`、`docs/mainline-contract-test-index.md`、`docs/development-roadmap.md`、`README.md`。

## Capabilities

### New Capabilities

- `layered-skill-discovery`: 定义 opt-in 的 AGENTS.md 分层发现顺序、跨层冲突策略、层数预算与失败分类。

### Modified Capabilities

- 无。未开启 `ancestor_layers` 时，`discoverByMode`、roots 解析、`skill.discovered` 既有字段、bundle mapping 与 sandbox allowlist 上界保持不变。

## Impact

- 代码：`runtime/config/runtime_hooks_middleware.go`、`runtime/config/config.go`、`skill/loader/loader.go`。
- 测试：`skill/loader/loader_layered_test.go`、`runtime/config/runtime_hooks_middleware_config_test.go`。
- 示例：无新增/修改示例。
- 配置/诊断：新增 3 个 opt-in 配置键；`skill.discovered` 新增 2 个 additive 事件字段；无 QueryRuns schema 变化。
- 兼容性：默认关闭，现有宿主行为不变；env 键为 `BAYMAX_RUNTIME_SKILL_DISCOVERY_ANCESTOR_LAYERS` 等。
- 风险：开启后祖先目录中的 `AGENTS.md` 可能带来非预期技能。缓解：显式 opt-in、`max_layer_depth` 预算、`global_root` 必须显式配置、当前目录层始终最后合并。
- 回滚：将 `ancestor_layers` 设回 `false` 即恢复旧行为；无持久化格式迁移。

## Example Impact Assessment

无需示例变更（附理由）：本能力为 opt-in 且默认关闭，现有示例均未配置 skill discovery，默认值下示例行为不变；新增“分层技能”示例需要额外目录树与隐私边界说明，超出本提案范围，文档已给出最小配置与顺序语义。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/runtime-config-diagnostics.md`, `skill/loader/README.md`, `docs/components/skills.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：skill loader maintainers
- 验证证据：`go test ./skill/loader/... -count=1`, `go test ./runtime/config/... -count=1`, `openspec validate layered-agents-md-instruction-loading --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | skill loader maintainers | 理由：不新增包或依赖方向，分层逻辑仍在 `skill/loader` |
| components | 修改文档 | `docs/components/skills.md` | skill loader maintainers | 补充分层发现职责与默认关闭边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | 新增 3 个配置键、默认值与校验规则 |
| contract/API | 修改文档 | `skill/loader/README.md` | skill loader maintainers | 固定层序、冲突策略与预算语义 |
| diagnostics | 修改文档 | `skill/loader/README.md` | skill loader maintainers | `skill.discovered` 新增 additive 字段 |
| examples | 修改文档 | `README.md` | skill loader maintainers | 示例清单注明分层发现为 opt-in、未新增示例且默认关闭 |
| CLI/integration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | env 键与 `env > file > default` 说明 |
| best practices | 修改文档 | `docs/components/skills.md` | skill loader maintainers | 建议用当前目录层覆盖、避免在祖先目录放置敏感技能 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | V 项状态与交付范围 |
