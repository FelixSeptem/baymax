## Implementation Tasks

### Contract

- [x] 新增 `tool/aci/aci.go` 与 `tool_aci_contract.v1` 类型。
- [x] 实现 `RenderToolDescription`：固定章节、参数排序、字节上限与 digest。
- [x] 实现 `EnforceTruncation`：head/tail/head_tail、UTF-8 边界、全量 digest 与证据引用。
- [x] 实现 `CheckParameterFidelity`：必填/未知/类型/enum 问题分类与 schema/args digest。
- [x] 新增 `tool/aci/README.md`。

### Tests

- [x] 描述章节顺序、参数排序、重复参数、超限与 digest 稳定性。
- [x] 截断未命中、三种策略、UTF-8 多字节边界、marker、全量 digest、引用存在性与非法边界。
- [x] 参数合法、缺必填、未知参数严格/宽松、类型不匹配、enum 不匹配、schema 非法、入参不被修改。

### Documentation

- [x] 新增 `docs/tool-aci-contract.md`。
- [x] 更新 `docs/runtime-module-boundaries.md` 与 `docs/README.md`。
- [x] 更新 `docs/mainline-contract-test-index.md`、`docs/development-roadmap.md` 与 `README.md`。

### Gate evidence

- [x] `go test ./tool/aci -count=1`。
- [x] `go test ./...`。
- [x] `go test -race ./...`。
- [x] `golangci-lint run --config .golangci.yml ./tool/aci/...`。
- [x] `pwsh -File scripts/check-docs-consistency.ps1`。
- [x] `pwsh -File scripts/check-openspec-documentation-impact.ps1`。
- [x] `pwsh -File scripts/check-openspec-example-impact-declaration.ps1`。
- [x] `pwsh -File scripts/check-openspec-roadmap-status-consistency.ps1`。
- [x] `openspec validate introduce-tool-aci-contract --strict`。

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
