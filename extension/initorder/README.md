# Extension Initialization Order

`extension/initorder` owns the `extension_init_order.v1` bootstrap ordering
contract. Hosts that load extensions and expose tools can validate that they
completed the canonical phases in order:

1. `config_validated` — configuration parsed and validated (fail-fast).
2. `trust_established` — the host has established workspace/user trust.
3. `extensions_activated` — plugins, hooks, MCP servers, and skills are loaded
   and may execute.
4. `tools_exposed` — tools become visible to the model.

`Validate` rejects extension activation before trust, tool exposure before
activation, duplicate phases, unknown phases, missing phases, and invalid
versions. It is a pure function: it performs no I/O, starts no subprocess, and
does not replace the host's authorization decisions.

## Why this exists

Two publicly reported Claude Code vulnerabilities came from ordering: hooks,
MCP servers, and other extensions could execute before the trust dialog was
accepted. The library cannot know when a host establishes trust, so it exposes
a deterministic contract the host can assert at bootstrap.

## Example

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

The host owns the actual ordering and must not treat a successful validation as
authorization. `Validate` only proves the declared phases were complete and
ordered.

## Example Impact Assessment

无需示例变更（附理由）：这是纯校验器，不改变 `examples/agent-modes` 的运行时路径、配置或标记。
