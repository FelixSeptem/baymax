# Owner 证据索引

规范化的[带版本索引](owner-evidence-index.v1.json)将显式
登记的公开语义映射到唯一 owner、一份 OpenSpec 主规范、测试、
replay fixture 或经论证的豁免、专用门禁、公开文档，
以及回滚/非目标边界。它当前登记了 resolver material
准入、provider 中立的 model-surface 证据与 source-adapter 生命周期；
它并不声称覆盖仓库中的每一份契约。

每项语义必须在真实归属边界处拆分。更新索引时，应同步更新其在
[文档归属](documentation-ownership.md)中的 source map 行。
运行 `pwsh -File scripts/check-owner-evidence-index-contract.ps1` 或
`bash scripts/check-owner-evidence-index-contract.sh`；标准质量
门禁会执行相同的检查。Active/archive 状态仍由 OpenSpec、
[路线图](development-roadmap.md) 与归档索引决定，而不是由本工件决定。

这是静态的离线证据，不是运行时注册表，也不构成执行、授权、
恢复、写入诊断或提交 effect 的权限。Replay
证据不能替代 source-owner 测试，也不能证明业务提交。要
回滚，删除索引、校验与链接即可；运行时 owner 与事实保持
不变。收窄某个运行时 port 需要单独的证据，证明有两个调用方
通过同一接口跨越 owner 边界。
