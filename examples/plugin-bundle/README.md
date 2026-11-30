# plugin-bundle

## Purpose

Demonstrates how a plugin bundle composes hooks, tools, skills and MCP servers
into validated `extension.Descriptor` identities, then pins the bundle into a
deterministic plugin lock and runs the existing extension admission gate.

## What It Demonstrates

- `plugin.ValidateBundle` normalizes and validates one bundle (name, semver,
  compatibility range, sha256 digest, source and contribution bounds).
- Each hook declares a canonical mount point (`before_reasoning`, `after_reasoning`,
  `before_acting`, `after_acting`, `before_reply`, `after_reply`); the example binds
  the `audit` hook to `before_acting`. The phase is declaration-only here — the host
  decides when to invoke the process hook.
- `plugin.DigestBytes` derives the bundle digest from manifest bytes.
- `plugin.Bundle.Descriptors` maps the hook and the two tools onto
  `extension.Descriptor` values (hooks first, then tools, each sorted by name).
- `extension.Admit` admits the first descriptor against runtime version
  `0.2.0` with no extra capabilities.
- `plugin.LockFromBundle`, `plugin.ApplyBundle`, `plugin.Lock.Save` and
  `plugin.LoadLock` produce and round-trip a `plugin.lock.v1` lock entry.

## Run

```bash
go run ./examples/plugin-bundle
```

## Expected Output

```text
plugin.bundle=valid
plugin.namespace=plugin:demo-echo
plugin.tool=plugin:demo-echo:echo
plugin.hook_phase=before_acting
plugin.descriptor_count=3
plugin.admission=allow
plugin.lock_entry=demo@0.1.0
plugin.lock_applied=ok
plugin.marketplace=none
plugin.dynamic_loading=none
plugin.side_effects=host
```

## Boundaries

- No marketplace, registry resolution or remote download.
- No dynamic loading: hooks are declared as process specs, not executed here.
- Mount points are declarative: a valid phase does not start, retry or terminate
  anything; the host performs lifecycle wiring and the existing hooks contract keeps
  the execution semantics.
- No signature trust or provenance verification: the digest is content
  addressing only, not authenticity.
- Admission is not installation: `plugin.admission=allow` only reports that the
  extension descriptor passed governance checks.

## Rollback Notes

Delete this example directory (`examples/plugin-bundle`) to revert the example.
The example writes only to an OS temporary directory and cleans it up.
