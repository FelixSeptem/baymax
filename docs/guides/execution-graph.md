# 执行图拓扑投影

`orchestration/graph` 提供一种有界、只读的规范化表示，用于比较执行拓扑。它不执行节点、不授权 effect、不持久化状态，也不恢复 checkpoint。

## 定义与编译

图定义包含 `GraphID`、`Version` 和若干节点。每个节点有一个 `ID` 以及可选的 `DependsOn` 标识符。`graph.Compile` 会裁剪 identity 与节点引用、对节点和依赖标识符排序、去除重复的依赖声明、拒绝非法边与环，然后返回确定性的拓扑顺序和 `sha256:` 拓扑摘要。

v1 的限制为：图和节点标识符 128 个 UTF-8 字节、version 32 字节、1,024 个节点、8,192 条唯一依赖边、规范化 JSON 1 MiB。编译会返回带类型的 `*graph.ValidationError`；非法输入不会返回部分的 `graph.Compiled` 值。稳定的错误码可区分缺失 identity/节点/依赖、标识符过长、重复节点、缺失依赖目标、环，以及每一项结构性限制。

当多个节点同时就绪时，投影使用节点标识符顺序作为确定性的平局裁决。该顺序只描述规范化拓扑；它不是跨各自独立运行的 source 的全局执行顺序或事件顺序。

## Owner 投影

- `(*workflow.Engine).ProjectExecutionGraph` 使用该 engine 既有的 workflow 能力校验并展开定义，然后投影 workflow 步骤依赖。Workflow 仍然负责条件、重试、超时、步骤执行、续跑与终态结果。
- `teams.ProjectExecutionGraph` 将 `serial` 任务输入顺序映射为依赖链；`parallel` 与 `vote` 映射为独立节点。Teams 仍然负责派发、投票、聚合、失败策略与续跑。
- `composer.ProjectChildExecutionGraph` 将一次 child 派发映射为一个节点。它不推断兄弟节点，也不声称给出完整的父级扇出图。Composer/scheduler 仍然负责 child 尝试与终态提交。

等价的图 ID、版本、节点 ID 和边在所支持的投影之间会得到相等的拓扑 identity。仅含单个 child 的投影不能与多节点的父图判定相等，除非该拓扑本身就是一个单节点。

## 摘要与恢复边界

`Identity.TopologyDigest` 只覆盖图 ID、版本、节点 ID 和依赖边。任务 payload、重试/超时策略、strategy 策略、权限、写入范围、effect 命名空间与回调都被刻意排除在外。拓扑摘要匹配只是比较证据，不等于授权、计划完整性或恢复资格。

请保留每个 owner 既有的 plan 与 checkpoint 摘要，用于绑定执行状态。尤其不要把 `TopologyDigest` 复制到 workflow/team/child 的续跑请求或 source 绑定中。新的投影 API 是增量式的，不会重写已持久化的 checkpoint。

## 配置与诊断

该契约不新增环境/文件配置、热更新键、QueryRuns 字段、RuntimeRecorder payload 字段或诊断事件。投影错误以带类型的 API 错误返回给调用方；诊断写入归属仍属于既有 owner 与 `observability/event.RuntimeRecorder`。

## 离线示例

运行 `go test ./examples/execution-graph -run TestOfflineExampleEmitsContractMarkers -count=1` 以验证 workflow/team 串行与并行的一致性、single-child 范围以及摘要分离。该示例只编译投影；它不会运行 workflow、team、child、scheduler、model 或 tool。

回滚只需停止对增量投影 API 的调用。无需进行配置或持久化迁移。
