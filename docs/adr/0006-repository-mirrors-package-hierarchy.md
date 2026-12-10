# Repository accessors mirror the package hierarchy

ADR 0004 put every model accessor directly on `Repository`: `Repository.Label()`,
`Repository.ISO639()`, `Repository.Person()`. The flat list grows with every
subtree and hides the package a model lives in: `Repository.Country()` beside
`Repository.CountrySubdivision()` gives no hint that both come from
`location/country`.

This supersedes the flat accessor shape of [ADR 0004](0004-repository-accessors-per-model.md).

The canonical packages are already organised as a tree, and callers think in
those terms: a country is under location, a categorized name is under person and
name.

## Decision

- `Repository` exposes one accessor per top-level directory: `Address()`,
  `Label()`, `Language()`, `Location()`, `Measurement()`, `Person()`,
  `Specification()`.
- Each directory is an unexported namespace with one accessor per child: a
  subdirectory (`Measurement().Time()`, `Person().Name()`) or a model from that
  package (`Location().Country()`, `Time().CategorizedDate()`).
- A leaf package whose directory name matches a model proxies that model:
  `Repository.Location().Country().Get(ctx, id)` works without repeating
  `Country`, while `Repository.Location().Country().CountrySubdivision()`
  reaches the sibling model. `Repository.Person()` and `Repository.Label()` behave
  the same way.
- The proxy methods are `Save`, `Get`, `Delete`, `Resolve`, and `Load`/`Find`
  where the model has them. They forward to the model namespace.
- Every namespace is built lazily and cached with one `sync.Once` per accessor,
  as in ADR 0004.
- Namespaces stay unexported: callers write the chain and never name the types.
- The flat accessors from ADR 0004 are removed, and call sites move to the
  chain. `Repository.Label().LabelGroup()` replaces `Repository.LabelGroup()`.

## Consequences

- A call reads as its import path: `Repository.Person().Name().CategorizedName()`,
  `Repository.Measurement().Time().CategorizedDate()`.
- Directory-named models can be used directly (`Repository.Person().Get`) and
  through the self accessor (`Repository.Language().Language().Get`), matching
  the directory tree without forcing a choice.
- Adding a model means adding one accessor to its directory namespace and one
  proxy when the directory takes the model's name.
- Duplicate model names in different directories are unambiguous because the
  chain differs (`Measurement().Length().LengthUnit()` vs
  `Measurement().Mass().MassUnit()`).
- The chain is longer for shallow models (`Language().Language()`), which is the
  cost of mirroring the tree consistently.
