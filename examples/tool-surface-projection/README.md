# Tool Surface Projection Example

This offline example demonstrates `tool_surface_projection.v1`:

- denied tools are removed from the model-visible surface;
- under `DeferSchemas`, only `MaxFullSchemas` tools keep full schemas;
- the remaining tools stay visible by name/description/digest but carry no schema body;
- the result is deterministic and records saved schema bytes.

Run it with:

```bash
go run ./examples/tool-surface-projection
```

The example does not call a model, a provider SDK, the network, or the filesystem.
