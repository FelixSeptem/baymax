# Source adapter 生命周期

`host/sourceadapter` 是一个可选启用、由宿主注入的外部投递库。
它提供单页轮询（`RunOnce`）与显式回调页（`Offer`），
而不是自动服务或 worker。source 负责不可变事实与不透明游标编码；宿主负责信任、授权、永久失效
判定与 effect CAS。

## 投递与重启

使用 SourceIdentity（kind/namespace/ID）、IdentityNamespace
与 CursorVersion 构造 Metadata。以构造参数注入相匹配的 Source、Consumer 与 Store；
Options 选择操作超时与页大小上限。
原生 history 封闭的 source kind 保持不变；不要仅为获得 history identity 就把
外部传输标注为 runner/mailbox。
Callback Observer 不能提供轮询或游标持久化。

一个 Fact 包含 ExternalID、Reference、Payload、与之匹配的 `sha256:` payload Digest，
以及绑定 source 的 NextCursor。各页绑定相同的 Metadata。Reference 上限为 256 个 UTF-8 字节（kind 为 64），payload 上限为 64 KiB，token 上限为 4096 字节，
页大小与最近已确认回执窗口上限为 200。Reference 拒绝
空白/控制字符；payload 是瞬时数据，绝不持久化。

适配器在产生 effect 之前先校验/分离整页，然后按 source 本地顺序处理。
它在每次 consumer 调用前持久化 Pending identity/fingerprint，且不推进 Cursor。只有 consumer 返回 `Sent` 或
`Gone` 才允许确认并清除 Pending；`Retryable`、错误与取消
会使该事实保持未确认状态并停止处理该页。此前已确认的事实保留。
`Gone` 需要宿主提供永久不可投递的证明，而不是超时。
Consumer 回调接收分离后的字节，并必须与 context 协作。

consumer effect 可能在其确认写入失败之前已成功。重试必须
使用相同的外部 identity 和宿主拥有的 effect CAS。Pending 证据
即使在进程重启后也能发现内容已改变的重试；最近 200 条已确认
回执可发现近期冲突。该窗口之外没有全局去重保证，适配器也不维护
业务 effect 账本。

## 存储与关闭

MemoryStore 是进程本地的。FileStore 仅支持同主机单写入者顺序
重新打开，使用有界严格 JSON 与原子 temp/rename 写入。一个
文件必须由一个存活实例独占；不提供独立实例、分布式 CAS 与掉电
事务保证。需要更广协调能力的宿主必须注入满足该契约的 store。

文件 JSON 外层结构最大 8 MiB（包含转义后的游标引用），
拒绝重复/未知键、尾部多余数据、过度嵌套、缺失 schema
或 source 绑定，且不存储 payload。Revision 耗尽时会在调用 consumer 之前失败，
做法是同时预留 pending 与确认写入。

CompareAndSwap 会将状态 Revision 精确推进一次并返回分离后的状态。
对于未知的外部 store，不能把 store 错误当作回滚的证明。写入结果
不确定后，应重新加载状态并与宿主 effect 对账。
损坏、超大或外来的文件会以 fail closed 方式处理，且不会被覆盖。

默认操作超时为五秒。Dispose 与 Abort 只取消
协作式的生命周期工作并拒绝后续操作；它们不控制
Run、source 执行、终态或 consumer effect。取消发生时
已被接纳的 store 提交仍可能完成；Load 是权威来源。
Health 保留有限 reason、有界 reference 与饱和计数器，不包含
payload 或原始依赖错误。并发操作会显式失败。

## 验证与回滚

使用 `go test ./host/sourceadapter -count=1` 与
`pwsh -File scripts/check-source-adapter-lifecycle-contract.ps1`（或
等价的 shell 门禁）。带版本的离线 replay 仅供参照，
绝不轮询 source，也不调用 consumer、tool、model 或网络。
[离线示例](../../examples/source-adapter-lifecycle/README.md)
展示了 sent/gone/retryable、abort 与 reopen。

回滚时停止轮询/offer，并保留最后一次已确认的游标、Pending
与宿主 effect 记录以供对账；绝不要为了强行重试而丢弃证据。
该 API 不新增运行时配置键、QueryRuns 字段、
RuntimeRecorder 写入方、原生 history owner 或执行终态 owner。
