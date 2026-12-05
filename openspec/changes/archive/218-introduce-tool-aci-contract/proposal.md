## Why

Baymax 的工具面目前由多处各自处理：`tool/local` 只校验参数类型，`tool/surfaceprojection` 只做披露与字节上限，`model/toolcontract` 只负责结果回灌。工具描述没有统一模板，工具输出截断没有统一协议，参数校验也不会显式报告“未知参数/枚举/类型”问题。结果是同一工具在不同宿主上呈现不同语义，模型看到的描述与真实 schema 容易漂移，截断后的证据也无法校验完整性。

AI Agent 书中的工具 ACI（Agent-Computer Interface）强调三件事：结构化描述模板、统一的截断协议、参数保真。Baymax 需要一个纯离线、provider-neutral 的契约层来固定这三件事。

## What Changes

- 新增 `tool/aci` 包与 `tool_aci_contract.v1` 契约。
- `RenderToolDescription`：按固定章节顺序渲染工具描述（用途、何时使用、何时避免、参数、副作用、失败模式、输出），参数按名称排序，超限 fail-closed。
- `EnforceTruncation`：统一 head/tail/head_tail 截断策略，按 UTF-8 rune 边界切分，返回全量 digest、返回字节数、原始字节数与可选证据引用。
- `CheckParameterFidelity`：对 schema/args 做只读校验，报告 `missing_required`、`unexpected_argument`、`type_mismatch`、`enum_mismatch`，输出 schema/args digest，不修改调用方输入。
- 不新增运行时配置键，不修改 runner、config、RuntimeRecorder、既有工具执行或 provider 入口。

## Capabilities

### New Capabilities

- `tool-aci-contract`: 工具描述模板、统一截断协议与参数保真的纯离线契约。

### Modified Capabilities

- 无。

## Impact

- 代码：新增 `tool/aci/aci.go`；无 I/O、无时钟、无随机数、无模型调用。
- 测试：`tool/aci/aci_test.go` 覆盖描述确定性/超限、截断边界/UTF-8/digest、参数保真问题分类。
- 文档：新增 `docs/tool-aci-contract.md`，并更新模块边界、文档索引、主线契约测试索引、路线图与 README。
- 兼容性：新增 API；既有 `tool/local`、`tool/surfaceprojection`、`model/toolcontract` 行为不变。
- 风险：宿主把截断后的内容当作完整证据。缓解：返回全量 digest 与 `truncated`/原始字节数，并要求引用可选证据。
- 回滚：删除 `tool/aci`、其测试与文档段落即可；无持久化迁移。

## Example Impact Assessment

无需示例变更（附理由）：本提案只新增离线纯函数 ACI 契约，不改变 `examples/agent-modes` 的运行时路径、配置键或预期标记。

## Public Semantic Documentation Commitment

- 对外语义变化：是
- 文档同步状态：已同步
- 维护文档：`docs/tool-aci-contract.md`, `docs/runtime-module-boundaries.md`, `docs/README.md`, `docs/mainline-contract-test-index.md`, `docs/development-roadmap.md`, `README.md`
- 维护 owner：tool maintainers
- 验证证据：`go test ./tool/aci -count=1`, `pwsh -File scripts/check-docs-consistency.ps1`

## Documentation Impact Assessment

| 文档域 | 变更 | 路径 | Owner | 证据 |
| --- | --- | --- | --- | --- |
| architecture | 新增文档 | `docs/tool-aci-contract.md` | tool maintainers | ACI 契约属于 provider-neutral 离线边界 |
| components | 修改文档 | `docs/runtime-module-boundaries.md` | tool maintainers | 新增 `tool/aci` 包依赖边界 |
| configuration | 修改文档 | `docs/tool-aci-contract.md` | tool maintainers | 说明不新增运行时配置键或默认值 |
| contract/API | 新增文档 | `docs/tool-aci-contract.md` | tool maintainers | `tool_aci_contract.v1` 类型、公式、错误码与 digest |
| diagnostics | 修改文档 | `docs/tool-aci-contract.md` | tool maintainers | 结果由宿主消费，不写 RuntimeRecorder |
| examples | 修改文档 | `docs/tool-aci-contract.md` | tool maintainers | 示例运行时路径与标记不受影响 |
| CLI/integration | 修改文档 | `docs/mainline-contract-test-index.md` | integration owner | 登记测试入口与验证命令 |
| best practices | 修改文档 | `docs/tool-aci-contract.md` | tool maintainers | 截断内容不得当作完整证据；参数不静默丢弃 |
| roadmap | 修改文档 | `docs/development-roadmap.md` | roadmap owner | 当前状态与归档状态登记 |
