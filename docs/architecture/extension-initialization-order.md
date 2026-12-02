# Extension Initialization Order

本页记录 Baymax 扩展初始化顺序的安全边界、当前实现证据与宿主接入契约。目标是把 Claude Code 公开披露的“扩展在信任建立前执行”风险转化为可校验的启动顺序。

## 规范顺序

1. `config_validated`：配置解析与校验完成；非法配置 fail-fast，不进入后续阶段。
2. `trust_established`：宿主建立工作区/用户信任。Baymax 是 library-first，信任判定由宿主拥有。
3. `extensions_activated`：plugin bundle、hooks、MCP server、skill 被加载并允许执行。
4. `tools_exposed`：工具进入模型可见工具面。

`extension/initorder` 的 `Validate` 拒绝以下情况：

- 扩展激活早于信任建立（`init_order_extension_before_trust`）；
- 工具暴露早于扩展激活（`init_order_tools_before_activation`）；
- 阶段乱序、重复、缺失、未知或版本不匹配。

## 当前实现证据

- `extension/plugin.ValidateBundle` 只校验声明式 bundle；hook 只声明 6 个 canonical phase，不由 `extension/plugin` 执行。见 [extensions.md](../components/extensions.md)。
- `extension/plugin/hookproc` 仅在宿主显式调用时以 argv 启动子进程，不经过 shell，不在包内重试。
- `runtime/config` 在启动与热更新阶段对非法配置 fail-fast，并原子回滚无效更新。
- `extension.Admit` 是准入事实来源；安装/加载不等于业务授权。

## 威胁模型

| 风险 | 结果 | 当前缓解 |
| --- | --- | --- |
| hook/MCP 在信任前执行 | 未信任代码执行 | 宿主必须在 `trust_established` 后才进入 `extensions_activated`；可用 `initorder.Validate` 断言 |
| 工具在扩展校验前暴露 | 模型可调用未校验能力 | `tools_exposed` 必须在 `extensions_activated` 之后 |
| 非法配置进入扩展阶段 | 半初始化状态 | `runtime/config` fail-fast + 原子回滚 |
| 扩展加载被误当授权 | 越权调用 | 授权仍由 security/tool governance 判定；加载不改变 permission |

## 宿主接入

```go
result, err := initorder.Validate(initorder.Input{
    Version: initorder.Version,
    Events: []initorder.Event{
        {Phase: initorder.PhaseConfigValidated, Source: "config"},
        {Phase: initorder.PhaseTrustEstablished, Source: "workspace"},
        {Phase: initorder.PhaseExtensionsActivated, Source: "plugin-bundle"},
        {Phase: initorder.PhaseToolsExposed, Source: "runner"},
    },
})
```

`Validate` 只证明声明顺序完整且合法，不替代授权，也不执行任何扩展。宿主应在信任建立后记录 `trust_established`，再加载扩展与暴露工具。

## 非目标

- 不在库内实现信任对话框、签名信任链或 marketplace。
- 不改变 `extension/plugin`、`hookproc` 或 `runtime/config` 的既有行为。
- 不新增运行时配置键或诊断 writer。

## 验证

```bash
go test ./extension/initorder/... -count=1
go test ./extension/plugin/... -count=1
```
