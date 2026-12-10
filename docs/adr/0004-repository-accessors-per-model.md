# Repository accessors are namespaces per model

`Repository` is one type with a flat method for every operation on every model
(`GetLabel`, `GetLabelGroup`, `InsertLabel`, …). The names grow with each model
and each verb, and reading `repo.GetLabel` beside `repo.GetLabelGroup` hides
which model an operation belongs to. Call sites need the model in the method
name to stay readable.

This supersedes the flat method set of
[Repository over models](0003-repository-over-models.md). The repository stays
the one client-facing entry point; each model gets a namespace inside it.

## Decision

- `Repository` exposes one accessor method per model, named after the model:
  `repo.Label()` and `repo.LabelGroup()`. Calls read
  `repo.Label().Get(ctx, id)`.
- Each accessor returns a per-model type that is not exported, such as
  `labelRepository`. The types stay unexported, so callers reach a model's
  operations only through the Repository and cannot name the type in their own
  signatures or struct fields.
- Accessors build their value lazily on first call and cache it, guarded by one
  `sync.Once` per accessor, so concurrent callers share a single instance.
- Methods inside a namespace drop the model prefix: `Get`, `Save`, `Delete`,
  `Find`, `Load`. Query types keep their names (`LabelQuery`), read beside the
  accessor.
- `Resolve` moves onto its model's namespace (`repo.Label().Resolve`), so the
  namespace, not the Repository, implements `label.Resolver` and fills a Label
  Group DTO's references.
- `Init(ctx)` is the only exported way to create the model tables. It calls an
  unexported `ensureTables`, which creates each model's tables only when they
  are missing, so it may be called more than once. Model operations assume
  `Init` has already been called; the accessors do not init.
- `Save` is the only exported write. It assigns an ID when the model has none
  and writes the model under its ID otherwise, inserting the row when it does
  not exist. `insert` and `update` stay unexported: each keeps its own
  validation and error mapping, and `Save` turns an update's `ErrNotFound` into
  an insert.
- A namespace checks referenced models through the database package inside its
  own transaction. It never calls another namespace, which would nest
  transactions.
- The flat methods are removed rather than deprecated; `dbtest.Repository` and
  the tests move to the accessor form in the same change.
- Repositories stay hand-written. A generic CRUD base was considered and
  rejected for now: the per-model differences (reference resolution, the seed
  `Load`, query filters) become function seams, which is more indirection than
  the duplicated method bodies it removes. The generator already planned in
  0003 remains the way to emit this shape.

## Consequences

- Adding a model adds one file and one accessor, instead of seven more methods
  on a Repository that every model shares.
- Call sites read `repo.Label().Get(ctx, id)`: one extra method call per
  operation, and no method name carries the model twice.
- Unexported accessor types make the accessor the only way in; passing a single
  model's operations as a value is not possible, which is the intent.
- Lazy construction costs one `sync.Once` per accessor. `Repository` holds only
  the store and the accessors.
- A caller that needs two models holds the Repository, not two namespaces,
  because the namespaces cannot be named in a signature.
