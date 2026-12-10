# Canonical models live under lang/go/canonical

The model packages sat directly beside the infrastructure packages under
`lang/go/`: `label`, `person`, `measurement`, `specification` and the rest next
to `database`, `repository` and `query`. Nothing in the layout separated the
canonical models — the library's product — from the plumbing that stores them,
so a reader scanning `lang/go/` saw every model tree and every tool package at
the same level.

## Decision

- Every canonical model package moves to `lang/go/canonical/<path>`, keeping its
  package name and its path below the root (`address/email-address`,
  `person/name`, `specification/iso/iso-3166`).
- `database`, `repository` and `query` stay at `lang/go/`.
- `validation` stays at `lang/go/` with the infrastructure: it is a generic
  package that declares field rules, not a model.
- The module path, every package name, and each package's
  `// Source of truth:` comment stay as they are. Only import paths change.
- The spec mapping becomes
  `canonical-entities/docs/<path>/<name>.md` → `lang/go/canonical/<path>/<name>.go`.
  `AGENTS.md` and the global notes name the new paths.
- Imports between models are rewritten to the new paths, and `database` and
  `repository` import the models from `lang/go/canonical/...`.

## Consequences

- Import paths grow by one segment, so every consumer of the library updates its
  imports. No type or package name changes.
- `lang/go/` now shows the product and its plumbing at a glance: `canonical/`
  for the models; `database`, `repository`, `query` and `validation` for
  infrastructure.
- A new model package can no longer collide with an infrastructure package at
  the same level.
- Generated files and their tests move with their package; nothing inside them
  changes beyond imports and gofmt alignment.
