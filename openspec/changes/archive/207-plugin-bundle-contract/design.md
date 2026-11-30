## Context and Ownership

- Owner：extension maintainers。
- 范围：新增 `extension/plugin`（仅标准库 + 既有 `extension` 包）与 `extension/plugin/hookproc`（仅标准库 + `extension`），以及离线示例 `examples/plugin-bundle`。
- 非目标：marketplace/registry、签名与信任链、插件依赖图、in-process 动态加载（Go plugin/WASM）、插件贡献的 slash command/prompt、跨机器安装、`extension` 准入语义变更。

## Contract

```go
type Bundle struct {
    Name       string
    Version    string
    Compat     string
    Digest     string
    Source     string
    Hooks      []HookSpec
    Tools      []ToolSpec
    Skills     []string
    MCPServers []MCPServerSpec
}

func ValidateBundle(in Bundle) (Bundle, error)
func (b Bundle) Descriptors() []extension.Descriptor
func Resolve(bundles []Bundle) ([]extension.Descriptor, error)
func ToolName(pluginName, toolName string) string // plugin:<name>:<tool>

type Lock struct {
    Schema  string
    Plugins []LockedPlugin
}

func LoadLock(path string) (Lock, error)
func (l Lock) Save(path string) error
func LockFromBundle(b Bundle, enabled bool) LockedPlugin
func VerifyLockedDigest(locked LockedPlugin, b Bundle) error
```

```go
type Request struct {
    Plugin    string
    Hook      string
    Phase     string
    RunID     string
    Iteration int
    Stream    bool
    Payload   map[string]any
}

type Response struct {
    Decision string // allow|deny|modify
    Output   string
    Reason   string
}

func NewRunner(cfg Config) (*Runner, error)
func (r *Runner) Call(ctx context.Context, req Request) (Response, error)
```

## Identity and Namespace

| 概念 | 规则 |
| --- | --- |
| bundle 名称 | `^[a-z][a-z0-9-]*$`，≤ 64 字节 |
| 公开工具名 | `plugin:<bundle>:<tool>`，用于模型可见工具名 |
| 描述符 identity | `<bundle>-<tool>` / `<bundle>-<hook>`，满足 `extension` 的 `^[a-z][a-z0-9-]*$` |
| 冲突 | 同一 bundle 内 hook/tool 重名或跨 bundle 坍缩到同一描述符 identity 时 fail-closed |

命名空间只做确定性命名，不做权限隔离；权限仍由既有 policy / sandbox / allowlist 决定。

## Lock Semantics

- `Schema` 固定 `plugin.lock.v1`；plugins 按 name 稳定排序后写入。
- `Save` 使用同目录临时文件 + `os.Rename` 原子替换；写入前先校验整个 lock。
- `VerifyLockedDigest` 比较 `sha256:<hex>` 与 bundle 当前 digest；不一致返回 `plugin.digest_mismatch`，不触碰已有文件。
- 锁文件只表达“已安装/已启用”，不表达“已准入”；准入仍由 `extension.Admit` 决定。

## Hook Process Protocol

- 每次调用启动一个新的子进程，`argv` 显式传入，禁止 shell 解析。
- 请求：stdin 单行 JSON；响应：stdout 单行 JSON；stderr 只作为有界诊断，不回显到模型上下文。
- 失败分类复用 `extension.Execute`：`extension.timeout`、`extension.panic`、`extension.invalid_result`、`extension.execution_failed`。
- 输出超过 `MaxOutputBytes` 视为 `plugin.output_overflow`，不解析半截 JSON。
- 非 0 退出码、非 JSON、未知 decision 均为 fail-closed；`FailurePolicy` 决定 skip/deny/degrade。

## Boundaries

- `extension/plugin` 只负责清单、命名空间与锁文件，不执行 hook、不注册工具、不写诊断。
- `hookproc` 只负责传输与失败分类，不解释业务 payload，不重试（重试由调用方决定）。
- 不新增 RuntimeRecorder 字段；只新增稳定 reason code。
- 不改变 Run/Stream 对等语义与终态仲裁。

## Risks

| 风险 | 缓解 |
| --- | --- |
| 把清单准入当安装成功 | 锁文件独立于准入；示例与文档固定三段边界 |
| 子进程输出污染模型上下文 | 输出字节上限 + 单行 JSON 严格解析 + stderr 不回显 |
| 命名空间与描述符 identity 不一致 | 单元测试覆盖双重映射与坍缩冲突 |
| 锁文件并发写坏 | 临时文件 + rename；写入前整体校验 |

## Example Impact Assessment

新增示例

`examples/plugin-bundle`。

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
