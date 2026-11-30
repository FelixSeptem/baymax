## Context

`skill/loader.Discover` 当前流程：读取 `runtime.skill.discovery` → `resolveDiscoveryRoots`（配置 roots 或 fallback root，去重排序）→ `discoverByMode`（按 mode 对每个 root 发现，first-wins 合并）。没有祖先遍历，也没有跨层优先级。

本设计在不改变默认路径的前提下新增分层路径。

## 层序与冲突

开启 `ancestor_layers` 后，`roots` 被展开为有序层列表：

1. `global_root`（若配置；最低优先级，只出现一次）
2. 每个 base root 的祖先目录，由最外层到最内层（受 `max_layer_depth` 限制）
3. base root 自身（最高优先级）

合并规则：

- 层内：沿用既有 first-wins（`hybrid` 下 agents_md 先于 folder）。
- 跨层：后出现的层覆盖前面层的同名技能（更具体者胜）。
- 输出：按 `name`，再按 `path` 稳定排序，保证跨进程确定性。
- 去重：root 路径大小写不敏感去重，保持首次出现顺序。

## 预算

- `max_layer_depth` 是“每个 base root 向上遍历的最大祖先层数”，默认 8；`0` 归一为默认值；合法范围 `0..32`。
- 全局层不计入该预算；base root 本身不计入。
- 预算耗尽的更外层目录不参与发现（就近优先）。

## 失败分类

| 条件 | 行为 |
| --- | --- |
| `global_root` 不可读 / 不是目录 | fail-fast，前缀 `runtime.skill.discovery.global_root` |
| `global_root` 含 NUL | fail-fast，同上 |
| `max_layer_depth` 超界 | 配置校验失败，前缀 `runtime.skill.discovery.max_layer_depth` |
| base root 缺失 | 沿用 `runtime.skill.discovery.roots[i]` 失败语义 |
| `ancestor_layers=false` | 完全走旧路径，不解析 global/ancestors |

## 可观测性

`skill.discovered` 事件新增 additive 字段：`ancestor_layers`（bool）、`layer_count`（int）。既有 `mode`/`count`/`latency_ms` 不变；不新增 QueryRuns 字段。

## 非目标

- 不建立全局 prompt registry。
- 不改变 Run/Stream 语义、bundle mapping 或 sandbox allowlist 上界。
- 不与 memory 的 session/project/global scope 混合；本能力只拥有技能发现顺序。
- 不把技能正文提前注入上下文；发现仍只产出 metadata，正文在触发后由既有 Compile 读取。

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

## Test Plan

- 分层顺序：global → outer → inner，同名技能描述来自 inner。
- 预算：`max_layer_depth=1` 时排除第二层祖先。
- 关闭：`ancestor_layers=false` 时只发现当前 root，与旧行为一致。
- 失败：`global_root` 缺失时返回稳定错误前缀。
- 配置：默认值、env 覆盖、`max_layer_depth` 超界、相对 `global_root` 拒绝。

## Risks / Mitigations

- 风险：祖先目录存在宿主不可控的 AGENTS.md。缓解：显式 opt-in + 默认关闭 + 文档建议不要在祖先目录放敏感技能。
- 风险：层数过多导致发现开销。缓解：`max_layer_depth` 预算默认 8、上限 32。
- 风险：跨平台路径大小写差异。缓解：去重与合并键统一小写，输出再按真实路径排序。
