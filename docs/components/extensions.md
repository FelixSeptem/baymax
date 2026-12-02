# Extensions（扩展）

## 职责

Extensions 通过公开生命周期接口扩展 tool、model、memory、MCP 等能力，不改变 core/runtime ownership。

## 拥有的事实与状态

extension manifest、版本、lifecycle hook 和 conformance evidence 由 extension owner 管理。

## 输入 / 输出

输入是宿主显式加载的 extension；输出是 capability、hook result 和 diagnostics。

## 依赖与禁止依赖

只能依赖公开 extension API 和稳定类型；禁止 monkey patch runner 或旁路 recorder。

## 生命周期 / 失败 / 回滚

discover → validate → initialize → run → close。初始化失败不污染宿主已生效配置；回滚通过卸载或上一个 manifest 完成。

## 插件包与进程外 hook

- `extension/plugin` 只做组合：`Bundle` 声明 hooks/tools/skills/mcp_servers，`ValidateBundle` 对有界字段 fail-closed，`Descriptors()` 复用既有 `extension.Descriptor`。
- 每个 hook 必须声明生命周期挂点（`phase`），取值复用运行时既有 6 个 phase：`before_reasoning|after_reasoning|before_acting|after_acting|before_reply|after_reply`。挂点是声明式契约：`before_acting`/`after_acting` 对应工具前后，`before_reply` 对应终态前；`extension/plugin` 不执行 hook，具体调用时机与失败语义仍由宿主和既有 hooks contract 拥有。缺失 phase 返回 `plugin.missing_field`，非法值返回 `plugin.invalid_field`，字段路径为 `hooks[i].phase`。
- 命名空间是确定性的：模型可见工具名为 `plugin:<bundle>:<tool>`，描述符 identity 为 `<bundle>-<item>`；跨 bundle 坍缩到同一 identity 时拒绝而不是按顺序择一。
- `plugin.lock.v1` 只表达已安装/已启用：按 name 稳定排序、临时文件 + rename 原子替换、digest 不一致 fail-closed；准入仍由 `extension.Admit` 决定，安装不等于业务提交。
- `extension/plugin/hookproc` 用显式 argv 启动子进程，单行 JSON 请求/响应，限制超时与输出字节；失败分类复用 `extension.Execute`，不经过 shell，不在包内重试。
- 明确不做：Go plugin/WASM 动态加载、marketplace/registry、签名信任链、全局插件注册表。

## 初始化顺序契约

`extension/initorder` 提供 `extension_init_order.v1`：宿主在 bootstrap 阶段声明并校验 `config_validated → trust_established → extensions_activated → tools_exposed`。校验器拒绝扩展早于信任、工具早于扩展、乱序/重复/缺失/未知阶段。它不执行扩展、不写 recorder、不替代授权。详见 [扩展初始化顺序](../architecture/extension-initialization-order.md) 与 [initorder 契约](../../extension/initorder/README.md)。

## 可观测性

每个 hook 记录 extension id、阶段、错误和耗时，遵守隐私边界。

## 验证 / 来源链接

`bash scripts/check-extension-lifecycle-contract-replay.sh`；`go test ./extension/plugin/... -count=1`；[插件包示例](../../examples/plugin-bundle/README.md)；[external extension guide](../external-adapter-template-index.md)、[设计原则](../architecture/design-principles.md)。
