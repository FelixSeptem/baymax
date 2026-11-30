## Context

运行时已有 6 个 canonical lifecycle phase（`runtime/config` 的 `RuntimeHookPhase*`），hooks/middleware 在 `core/runner` 中按这些 phase 调用。`extension/plugin` 的 `HookSpec` 只描述子进程命令，未声明挂点，宿主只能自行约定。

## Decision

在 `extension/plugin` 增加声明式 `phase`：

- 常量为插件包自己的字符串集合，与运行时 phase 名称一致。
- `ValidateBundle` 对缺失/非法 phase fail-closed，复用既有 `plugin.missing_field` / `plugin.invalid_field` 分类与字段路径。
- normalize 为小写去空格，保持与运行时 phase 比较一致。
- `HookPhases()` 返回副本，供宿主/文档/测试枚举，避免外部修改内部切片。

## Why not import runtime/config

`extension/plugin` 是低层组合包，不依赖 `runtime/*`（模块边界）。复制 6 个字符串并用契约测试固定集合，比引入反向依赖更安全；phase 词表本身已是运行时公开词表，变更需要同步两侧，测试会在插件侧显式断言集合。

## Execution boundary

`extension/plugin` 不执行 hook：`Bundle.Descriptors()` 只产出描述符，`hookproc.Runner.Call` 的请求已带 `phase` 字段，由宿主在正确时机传入。phase 校验不产生任何调度、终态或诊断副作用。

## Failure semantics

| 条件 | 分类 | 字段 |
| --- | --- | --- |
| phase 为空 | `plugin.missing_field` | `hooks[i].phase` |
| phase 非 canonical | `plugin.invalid_field` | `hooks[i].phase` |
| command 缺失 | `plugin.missing_field`（既有） | `hooks[i].command` |

顺序：name → 重复 name → phase → command，保证错误稳定可预期。

## Test Plan

- `TestValidateBundleHookPhase`：缺失、非法、大小写/空格归一化。
- `TestHookPhasesCanonicalMountPoints`：集合等于 6 个 canonical phase，包含 `before_acting`/`after_acting`/`before_reply` 三个最小挂点，拒绝未知值。
- 既有 bundle 测试更新 `validBundle` 的 hook phase，确保正向路径不回归。
- 示例 `go run ./examples/plugin-bundle` 输出新增 phase 标记。

## Non-Goals

- 不在 `extension/plugin` 内实现调度、重试、终态或诊断写入。
- 不改变 hookproc 协议、超时/输出上界或失败分类。
- 不新增运行时配置键。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/components/extensions.md`, `docs/mainline-contract-test-index.md`, `examples/plugin-bundle/README.md`, `docs/runtime-config-diagnostics.md`, `docs/diagnostics-replay.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：extension maintainers
- 验证证据：`go test ./extension/plugin/... -count=1`, `go run ./examples/plugin-bundle`, `openspec validate lifecycle-hook-mount-points --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 无需文档变更（附理由） | — | extension maintainers | 理由：不新增包或依赖方向，phase 只是既有组合层字段 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 增加挂点集合、稳定错误码与声明式边界 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | extension maintainers | 说明 bundle hook phase 复用既有 lifecycle phase 词表，无新增配置键 |
| contract/API | 修改文档 | `docs/components/extensions.md` | extension maintainers | `HookSpec.phase` 必填与取值契约 |
| diagnostics | 修改文档 | `docs/diagnostics-replay.md` | extension maintainers | 说明 phase 声明不是诊断事件源 |
| examples | 修改文档 | `examples/plugin-bundle/README.md` | extension maintainers | 示例声明 before_acting 与新输出行 |
| CLI/integration | 修改文档 | `examples/plugin-bundle/README.md` | extension maintainers | `go run ./examples/plugin-bundle` 期望输出更新 |
| best practices | 修改文档 | `docs/components/extensions.md` | extension maintainers | 挂点声明不等于执行接线 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | T 项状态与范围 |

## Risks / Mitigations

- 风险：把 phase 当执行接线。缓解：文档/示例明确声明式边界。
- 风险：phase 词表漂移。缓解：插件侧常量 + 全量集合测试，运行时侧既有 phase 测试。
- 风险：新增必填字段破坏既有调用。缓解：0.x 阶段显式记录，示例与文档给出迁移方式（补 `phase`）。
