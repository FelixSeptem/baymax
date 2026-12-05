## Context

工具 ACI 由多个现有包分担：`tool/local` 负责执行与基础类型校验，`tool/surfaceprojection` 负责披露与 schema 字节预算，`model/toolcontract` 负责结果回灌。它们都不定义“如何写描述”“如何截断输出”“未知参数如何处理”。把这些规则放进新的纯函数包，可以避免改变既有执行路径，同时给宿主一个可测试的契约。

## Decision

新增 `tool/aci`，版本 `tool_aci_contract.v1`，公开三个入口：

- `RenderToolDescription(DescriptionInput) (Description, error)`
- `EnforceTruncation(TruncationInput) (TruncationResult, error)`
- `CheckParameterFidelity(ParameterFidelityInput) (ParameterFidelityResult, error)`

### 描述模板

- 固定章节顺序：`Purpose`、`Use when`、`Avoid when`、`Parameters`、`Side effects`、`Failure modes`、`Output`。
- 参数按 `name` 排序，重复名称 fail-closed。
- 文本按行拼接，末尾无隐式空白；`MaxBytes` 缺省 4096，必须为正；超过上限返回 `aci_description_overflow`，不静默截断。
- 输出包含 `Text`、`Bytes` 与 SHA-256 `Digest`。

### 截断协议

- `MaxBytes` 缺省 65536，必须 `>= 64` 且大于 marker 长度。
- 策略：`head`、`tail`、`head_tail`（缺省 `head_tail`）；marker 缺省 `\n...[truncated]...\n`。
- 只在 UTF-8 rune 边界切分；`head_tail` 在可用字节内对半分给首尾。
- 输出 `Truncated`、`OriginalBytes`、`ReturnedBytes`、`FullDigest`（始终是全量内容的 SHA-256）、`Strategy`、`Marker`、`EvidenceReference` 与 `ReferencePresent`。
- 未截断时 `FullDigest` 与内容 digest 一致，`Truncated=false`。
- 截断且未提供证据引用时仍返回 digest，但 `ReferencePresent=false`，宿主必须显式处理。

### 参数保真

- schema 必须是 object；`properties`、`required`、`additionalProperties` 按 JSON Schema 语义读取。
- 必填缺失 → `missing_required`；未声明参数且 `additionalProperties=false` → `unexpected_argument`；未声明参数但允许附加属性 → 不报错。
- 基础类型（string/boolean/integer/number/object/array）与 `enum` 必须匹配；不匹配 → `type_mismatch` / `enum_mismatch`。
- 不修改 schema 或 args；输出 `SchemaDigest`、`ArgsDigest` 与 `Issues`，`OK = len(Issues)==0`。
- schema 非法或无法序列化 → `aci_schema_invalid`，fail-closed。

## Invariant

- 纯函数：无 I/O、无时钟、无随机数、无子进程、无模型调用。
- 只读：不修改入参 map、不写 RuntimeRecorder、不执行工具。
- 同一输入产生相同文本、排序、digest 与 issues 顺序。
- 不改变 `tool/local`、`tool/surfaceprojection`、`model/toolcontract` 或任何运行时配置。

## Failure matrix

| 条件 | 错误码 |
| --- | --- |
| 版本不匹配、必填字段为空、重复参数名、非法策略 | `aci_schema_drift` |
| 描述超过 `MaxBytes` | `aci_description_overflow` |
| `MaxBytes` 小于最小值或 marker 长度 | `aci_truncation_bounds` |
| schema 非 object、required/properties 结构非法、无法序列化 | `aci_schema_invalid` |

## Non-Goals

- 不执行工具、不做网络、权限或 sandbox 判定。
- 不替代 `tool/local.ValidateArgs` 或 `tool/surfaceprojection.Project`。
- 不定义 provider 私有字段或 SDK 映射。
- 不新增配置键、CLI、示例或生产入口。

## Test Plan

- 描述渲染：章节顺序、参数排序、重复参数拒绝、超限拒绝、digest 稳定。
- 截断：未截断、head/tail/head_tail、UTF-8 多字节边界、marker 保留、全量 digest、引用存在性、非法边界。
- 参数保真：合法、缺必填、未知参数（严格/宽松）、类型不匹配、enum 不匹配、schema 非法、digest 稳定且不修改入参。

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

## Risks / Mitigations

- 风险：宿主忽略 `Truncated` 或 `FullDigest`。缓解：字段命名显式，文档要求同时读取 `OriginalBytes` 与 `FullDigest`。
- 风险：参数校验与 `tool/local` 重复。缓解：本包只做只读诊断，不参与执行路径；两者可以并存。
- 风险：描述模板过严。缓解：章节固定但内容可选，空章节渲染为 `None.`。
