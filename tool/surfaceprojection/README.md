# Tool Surface Projection

`tool/surfaceprojection` owns the offline `tool_surface_projection.v1` contract.
It turns an already-admitted tool snapshot into a bounded, deterministic
model-visible surface:

- `DenyTools` and `AllowTools` are applied before disclosure, so denied tools
  never reach the model-visible surface.
- When `DeferSchemas` is enabled, at most `MaxFullSchemas` tools keep full
  schemas; the rest are deferred and carry only name, description, schema
  digest, and original byte count.
- The package never accepts raw schema bodies. Inputs carry a SHA-256 digest and
  a byte count, so the projection result is safe for diagnostics and replay.
- Output ordering is deterministic (name, then id), and the result digest is
  stable for the same input.

## Policy

| Field | Default | Meaning |
| --- | --- | --- |
| `MaxTools` | 128 | Input snapshot bound; overflow fails fast. |
| `MaxFullSchemas` | 24 | Full-schema slots when `DeferSchemas` is true. |
| `MaxNameBytes` | 128 | Per-tool name bound. |
| `MaxDescriptionBytes` | 512 | Per-tool description bound. |
| `MaxSchemaBytes` | 1048576 | Per-tool schema byte bound. |
| `DeferSchemas` | false | Enable progressive disclosure. |
| `DenyTools` | empty | Deny wins over allow. |
| `AllowTools` | empty | Non-empty means allowlist-only. |

The host owns policy values and remains responsible for authorization. This
package only computes the bounded surface; it does not execute tools, call
models, or write diagnostics.

## Reason Codes

- `tool_surface_denied`
- `tool_surface_allowlist_applied`
- `tool_surface_deferred_requested`
- `tool_surface_deferred_overflow`

Error codes: `projection_invalid_version`, `projection_invalid_policy`,
`projection_invalid_tool`, `projection_duplicate_tool`,
`projection_missing_admission`, `projection_schema_overflow`,
`projection_snapshot_overflow`, `projection_tool_count_overflow`.

## Example Impact Assessment

新增示例：`examples/tool-surface-projection` 以离线方式演示 deny 过滤、
schema 延迟披露与确定性结果。
