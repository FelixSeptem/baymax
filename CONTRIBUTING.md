# 贡献指南（Contributing）

## 开发准备

前置条件：

- Go 1.26.10 或更新的兼容安全补丁版本（语言版本为 `go 1.26.0`，验证工具链由 `go.mod` 的 `toolchain go1.26.10` 声明）
- golangci-lint
- govulncheck（建议预装；完整质量门禁默认以 strict 模式执行，未预装时脚本通过 `go run` 获取并运行官方工具）

默认 `GOTOOLCHAIN=auto` 会按 `go.mod` 自动选择或下载声明的工具链；CI 的 `go-version-file: go.mod` 同样读取该声明。离线或设置 `GOTOOLCHAIN=local` 的环境应预装符合补丁基线的 Go，并先用 `go version` 确认实际版本。工具链下载、漏洞数据库访问或扫描失败均应解决其原因，不得通过 warn、关闭扫描或修改阈值完成安全修复。

安装依赖：

```bash
go mod tidy
```

## 本地质量检查

Linux/macOS：

```bash
bash scripts/check-quality-gate.sh
```

Windows PowerShell：

```powershell
pwsh -File scripts/check-quality-gate.ps1
```

提交 PR 前至少执行：

```bash
go test ./...
go test -race ./...
golangci-lint run --config .golangci.yml
openspec validate --all
bash scripts/check-docs-consistency.sh
bash scripts/check-openspec-documentation-impact.sh
bash scripts/check-openspec-example-impact-declaration.sh
```

## Pull Request 流程（必填）

1. 保持变更聚焦，避免无关改动混入。
2. 行为/配置/契约变化必须同步更新文档。
3. 行为变化必须补充或更新测试。
4. 在 PR 模板中完整填写必填段落与检查项。
5. CI 通过后再请求评审。

PR 模板为中文优先，接受英文内容；但结构与必填检查项必须完整。

默认 CI 在 pull request 事件执行 `contribution-template-gate`。建议在分支保护中将其设为 required status check。
DX D1 补充 `diagnostics-replay-gate`（replay 契约回归），建议同样设为 required status check。

## 提案与功能分支生命周期

每个需要实施的 OpenSpec 提案使用一个语义化功能分支，功能分支的生命周期与提案实施周期一致：

1. 创建提案前先同步最新基准分支（默认是 `master`），并从该基准创建功能分支。
2. 提案的 proposal、design、spec、tasks、代码、测试和文档改动全部在该功能分支内完成；不得在基准分支直接实施。
3. 实施完成后，必须按提案流程完成验证和归档，再将功能分支合并回最新基准分支并推送。
4. 合并结果完成验证后，删除已合并的本地功能分支及其关联 worktree；不得保留已结束提案的长期功能分支。
5. 下一个提案必须重新从最新基准分支切出新的功能分支。未合并分支不得删除，除非明确确认放弃该提案及其提交。

缓存、测试输出和其他未跟踪本地运行产物不属于功能分支生命周期清理范围，除非另有明确清理请求。

## OpenSpec 提案要求

每个新提案还必须在 `proposal.md`、`design.md`、`tasks.md` 中填写 Documentation Impact Assessment，逐项覆盖 architecture、components、configuration、contract/API、diagnostics、examples、CLI/integration、best practices、roadmap。每行必须选择 `新增文档`、`修改文档` 或带理由的 `无需文档变更（附理由）`，并在需要文档时写明 affected paths、owner 和 verification。门禁：`scripts/check-openspec-documentation-impact.sh` / `.ps1`。

涉及运行时行为、配置语义、诊断 schema 或 contract 预期变化时，提案工件（`proposal.md`、`design.md`、`tasks.md`）必须包含 `example impact assessment` 声明，且值只能是以下三种之一：

- `新增示例`
- `修改示例`
- `无需示例变更（附理由）`

缺少声明或声明值不合法时，提案视为不完整，不应进入实施阶段。

## 评审检查清单（Required）

- 测试已更新，或给出不更新的理由。
- 用户可见变化已同步文档。
- 变更影响（含 breaking 风险）已明确说明。
- 如有迁移影响，已在 `CHANGELOG.md` 或 PR 说明中标注。

## Community Conduct

本项目遵循 `CODE_OF_CONDUCT.md`。
参与贡献即表示同意遵守该规范。

## 安全报告

漏洞报告请使用 `SECURITY.md` 中的邮箱私报流程（非公开 issue）。

## 文档治理待办

以下为非提案类文档治理任务，不进入 OpenSpec 提案流程；完成后随常规 PR 提交即可。

- [ ] AGENTS.md 按「目录页」收缩：主文件只保留硬约束与入口链接，操作细节（构建缓存路径、归档脚本用法等）下沉到 `docs/` 对应页面并以链接引用；只写不变量，不微管实现。来源：前沿 harness 拆解系列调研结论；历史归档见 [归档索引](openspec/changes/archive/INDEX.md)。

## 治理口径说明

- 当前处于 pre-1.x 阶段，不提供兼容性承诺。
- 维护范围为最新 minor 线，旧 minor 回溯修复为 best-effort。
