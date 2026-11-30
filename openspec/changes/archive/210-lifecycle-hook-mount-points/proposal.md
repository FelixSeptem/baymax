## Why

`extension/plugin` 的 `HookSpec` 只声明 `name`/`command`/`timeout_ms`，没有声明钩子应挂在 Run/Stream 生命周期的哪个位置。宿主无法以契约方式表达“工具执行前/后”“终态前”等挂点，只能在宿主代码里硬编码，容易与运行时 hooks/middleware 的 6 个 phase 漂移。

本提案在同一 hooks/middleware 域内做增量：给插件包 hook 增加必填 `phase` 字段，复用运行时既有的 6 个生命周期 phase，作为声明式挂点契约。`extension/plugin` 仍不执行 hook、不写诊断、不拥有第二套终态语义。

## What Changes

- `extension/plugin`：
  - `HookSpec` 新增必填 `phase` 字段。
  - 新增 `HookPhase*` 常量、`HookPhases()` 与 `ValidHookPhase()`，取值与运行时 6 个 phase 对齐。
  - 校验：缺失 phase → `plugin.missing_field`（字段 `hooks[i].phase`）；非法值 → `plugin.invalid_field`；normalize 为小写去空格。
- `examples/plugin-bundle`：hook 声明 `before_acting`，输出新增 `plugin.hook_phase=before_acting`。
- 文档：`docs/components/extensions.md`、`docs/mainline-contract-test-index.md`、`examples/plugin-bundle/README.md`、`docs/development-roadmap.md`、`README.md`。

不改动：hookproc 子进程协议、超时/输出上界、失败分类、`extension.Admit`、锁文件与运行时 hooks 配置。

## Capabilities

### New Capabilities

- 无。

### Modified Capabilities

- `plugin-bundle-contract`：新增“插件 hook 必须声明 canonical 生命周期挂点”的要求；既有 bundle 校验、命名空间、锁文件与 hookproc 边界保持不变。

## Impact

- 代码：`extension/plugin/bundle.go`、`examples/plugin-bundle/main.go`。
- 测试：`extension/plugin/bundle_test.go`（缺失/非法/归一化/挂点集合）。
- 示例：`examples/plugin-bundle`（hook phase 与输出）。
- 配置/诊断：无新增配置键或诊断字段。
- 兼容性：`HookSpec` 新增必填字段；已归档 207 的插件包尚处 0.x，未接入宿主的调用方需补 `phase`。这是本提案唯一的 breaking 面，已在示例与文档固定。
- 风险：宿主把“声明 phase”误当“已接线执行”。缓解：文档与示例明确 phase 是声明式，执行与失败语义仍属宿主和既有 hooks contract。
- 回滚：移除 `Phase` 字段与相关校验、恢复示例与文档即可；无持久化格式迁移。

## Example Impact Assessment

修改示例

`examples/plugin-bundle` 的 hook 声明 `before_acting` 并输出 `plugin.hook_phase=before_acting`，同时声明挂点只做声明、不执行 hook。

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
