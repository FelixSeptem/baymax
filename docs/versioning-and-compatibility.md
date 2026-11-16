# 版本与兼容性

## 版本策略

本项目使用语义化版本号表示法（`MAJOR.MINOR.PATCH`）标识发布。

- 在 pre-`1.0.0` 阶段，版本递增用于传达变更范围，但**不**意味着严格的兼容性保证。
- `MAJOR`/`MINOR`/`PATCH` 标签是面向维护者与用户的最佳努力信号，在 `1.0.0` 之前不构成兼容性契约。
- 当前治理姿态保持在 `0.x`，并且默认情况下 does **not** imply `1.0.0/prod-ready` commitments（即不构成此类承诺）。

在稳定发布之前，可以使用预发布标识符（例如 `-rc.1`）。

## Pre-1.x 兼容性姿态

在 `1.0.0` 之前，本仓库**不**对以下方面提供兼容性承诺：

- 公开 API 行为。
- 运行时配置字段形态与被接受的枚举集合。
- 诊断/事件契约细节。

维护者仍力求尽量减少不必要的破坏，并通过 changelog 与 release notes 记录有意义的行为变更。

## 变更披露

当变更具有迁移影响时，维护者 SHOULD 记录：

- 变更了什么。
- 为什么变更。
- 建议的迁移方向（如有）。

`CHANGELOG.md` 仍是主要的披露入口。

## 维护窗口

- 支持线：仅最新 minor。
- 安全与缺陷修复优先覆盖最新 minor 线；更旧的 minor 为尽力而为。

## Go 版本基线

- Go 语言版本：`1.26.0`；安全校验工具链基线为 `1.26.10` 或更晚的兼容补丁版本。
- `go.mod` 声明 `toolchain go1.26.10`。在 `GOTOOLCHAIN=auto` 下，Go 会在需要时选择或下载该工具链；CI 通过 `go-version-file: go.mod` 读取同一声明。也可能选中已安装的更新兼容工具链。
- 离线环境与 `GOTOOLCHAIN=local` 用户必须显式安装该补丁工具链，并用 `go version` 确认。下载或漏洞数据库访问失败属于验证失败，而非扫描成功。
- 依赖修复依据最新的严格 `govulncheck ./...` 结果与修复版本所需的最小兼容模块图。新的安全公告必须在不关闭严格扫描、不改变质量阈值的前提下解决。

## Provider 兼容级别

当前 provider 适配器：

- `model/openai`
- `model/anthropic`
- `model/gemini`

兼容级别：

- `stable`：契约受主线测试覆盖并有文档化的行为保证。
- `experimental`：可用，但行为面可能快速演进。
- `internal`：不供外部使用。

当前基线分类：

- OpenAI/Anthropic/Gemini 适配器：在仓库契约层面（`Generate`/`Stream` 与错误分类映射）为 `stable`。
- Provider 特定的扩展语义：在 pre-1.x 阶段可能快速演进，并在 docs/changelog 中增量记录。

## 文档事实来源

为避免漂移，治理策略维护在：

- 本文件（`docs/versioning-and-compatibility.md`）
- `docs/development-roadmap.md`（pre-1 路线图范围 + 提案准入规则）
- `README.md`（面向贡献者的发布快照）
- `CHANGELOG.md`（逐次发布变更）

## Pre-1 提案准入基线（Pre-1 Proposal Admission Baseline）

在 `1.0.0` 之前，提案应保持有界且可评审：

- Capability additions are allowed in `0.x`：只要满足准入字段与质量门禁要求，就允许新增能力。
- 必填字段：`Why now`、风险、回滚、文档影响、验证命令。
- 客观类别：每个提案至少映射到路线图治理中的一个有界目标类别。
- 长期平台化议题仍作为已记录的方向，而非近期执行范围。
