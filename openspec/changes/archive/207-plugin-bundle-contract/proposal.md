## Why

现有 `extension` 包只治理单个 hook/tool 描述符：没有“插件包”这一分发单元，没有命名空间隔离，没有安装锁文件，第三方 hook 与宿主同进程执行。宿主要把多个 hook/tool/skill/MCP server 作为一个整体安装、启停和回滚时，必须自建清单格式、命名冲突策略、锁文件与子进程协议，容易把“准入通过”误当“已安装”，也容易让第三方代码直接污染 runtime 内存。

本提案交付 reference-only 插件包契约与最小进程外 hook runner：清单校验、命名空间、锁文件原子应用与有界子进程协议固定为可验证端口，不改变既有 `extension` 准入语义、Run/Stream 终态与 RuntimeRecorder 单写入口。

## What Changes

- 新增 `extension/plugin`：`Bundle` 清单（hooks/tools/skills/mcp_servers）与有界校验；`Descriptors()` 复用既有 `extension.Descriptor` 准入；`ToolName` 生成 `plugin:<name>:<tool>` 命名空间；`Lock` 锁文件确定性排序、原子写入与 digest 校验。
- 新增 `extension/plugin/hookproc`：argv-only 子进程 hook runner，单行 JSON 请求/响应协议，复用 `extension.Execute` 的 timeout/panic/failure policy 分类，限制输出字节；不经过 shell，不加载 Go plugin/WASM。
- 新增 `examples/plugin-bundle` 离线示例：清单校验 → 命名空间 → 准入 → 锁文件应用，输出无 marketplace/无动态加载的副作用声明。
- 更新 `docs/components/extensions.md`、`docs/runtime-module-boundaries.md`、`docs/mainline-contract-test-index.md`、`docs/runtime-config-diagnostics.md`、`docs/diagnostics-replay.md`、`docs/development-roadmap.md` 与 `README.md`。

## Capabilities

### New Capabilities

- `plugin-bundle-contract`: 定义插件包清单边界、命名空间、安装锁文件与进程外 hook 协议，以及“准入不等于安装、安装不等于业务提交”的边界。

### Modified Capabilities

- 无。`extension` 的描述符校验、来源优先级、能力协商、代际重载与失败分类保持原语义；本提案只在其上新增 bundle 组合与子进程传输。

## Impact

- 代码：`extension/plugin`（新增）、`extension/plugin/hookproc`（新增）。
- 测试：`extension/plugin/bundle_test.go`、`extension/plugin/lock_test.go`、`extension/plugin/hookproc/runner_test.go`。
- 示例：`examples/plugin-bundle`（新增）。
- 配置/诊断：无新增运行时配置键、QueryRuns 字段或诊断 writer；仅新增稳定 reason code（`plugin.*`）。
- 兼容性：纯新增包；未接入的宿主行为不变。
- 风险：宿主把清单准入当安装成功，或把子进程 hook 的 `allow` 当业务授权。缓解：锁文件 digest 校验、示例与文档固定“准入→安装→执行”三段边界。
- 回滚：删除新增包与示例即可；无持久化格式迁移、无配置默认值变化。

## Example Impact Assessment

新增示例

`examples/plugin-bundle` 演示清单校验、命名空间、准入与锁文件原子应用，并输出 `plugin.marketplace=none`、`plugin.dynamic_loading=none` 的副作用声明。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`README.md`, `docs/components/extensions.md`, `docs/runtime-module-boundaries.md`, `docs/mainline-contract-test-index.md`, `docs/runtime-config-diagnostics.md`, `docs/diagnostics-replay.md`, `docs/development-roadmap.md`, `examples/plugin-bundle/README.md`
- 维护 owner：extension maintainers
- 验证证据：`go test ./extension/plugin/... -count=1`, `go run ./examples/plugin-bundle`, `pwsh -File scripts/check-docs-consistency.ps1`, `openspec validate plugin-bundle-contract --strict`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 修改文档 | `docs/runtime-module-boundaries.md` | extension maintainers | 新增 extension/plugin 组合层与 hookproc 子进程边界 |
| components | 修改文档 | `docs/components/extensions.md` | extension maintainers | 补充插件包清单、命名空间与锁文件职责 |
| configuration | 修改文档 | `docs/runtime-config-diagnostics.md` | runtime maintainers | 说明无新增配置键，仅新增 plugin.* reason code |
| contract/API | 修改文档 | `docs/mainline-contract-test-index.md` | extension maintainers | 登记 bundle/lock/hookproc 契约测试与聚焦命令 |
| diagnostics | 修改文档 | `docs/diagnostics-replay.md` | runtime maintainers | 说明插件包 fixture 为只读契约证据，不是持久化事件源 |
| examples | 新增文档 | `examples/plugin-bundle/README.md` | extension maintainers | 新增离线示例与副作用声明 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | extension maintainers | 示例入口与聚焦测试命令 |
| best practices | 修改文档 | `docs/components/extensions.md` | extension maintainers | 固定“准入不等于安装”和 argv-only 子进程约束 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态与范围边界 |
