# Repository over models, database over DTOs

> Superseded in part by [ADR-0007](0007-shared-resolver-package.md): the
> resolution helpers live in one shared `lang/go/resolve` package again, not per
> model. The rest of this decision stands.

The persistence layer is split in two. The `database` package owns the dialect-specific SQL: table definitions, parameter placeholders, and one function per operation for each model. The `repository` package is the only package clients import: it validates models, assigns IDs, runs transactions in the database package, and resolves references. Models are what both layers exchange; DTOs are only for communicating with other systems.

This replaces the earlier plan in [SQL](../global-notes/sql.md), where each model's generated SQL read and wrote its DTO directly. The DTO's job is to hold references as IDs for external callers; that shape was carrying a storage concern it does not need to own.

## Decision

- `repository.New(db, dialect)` returns one `Repository`. Its methods take and return models (`InsertLabel(ctx, label.Label)`), and deletes take an ID.
- The repository validates every write before it starts a transaction, and validates every row it reads after resolving it. Missing rows return `repository.ErrNotFound`. A stored row that fails model validation returns `repository.ErrInvalidStored`, with the model's error in the chain, so a caller can tell corrupt storage from a bad argument.
- The repository reads references as IDs from the database package and resolves them itself, so a repository is the resolver for the models it serves.
- The `resolver` package is removed. Each model package declares its own `Resolver`, `ErrResolve`, and the resolve helpers its DTO needs.
- Values cross into SQL through the models and their field types: IDs marshal and scan as text, and primitives convert themselves.
- IDs are assigned in the repository when a model has none. Rows are looked up by ID and their internal rowid is read back with a second query, which works the same on SQLite, PostgreSQL, and MySQL.
- DDL lives in the database package (`EnsureTables` in the repository creates it only when absent).

## Consequences

- DTO conversion and exchange are independent of storage; changing a DTO does not change a table.
- Adding a model means writing its table definitions and operations once, not duplicating a DTO path.
- Every write that touches references costs a lookup per reference before it can validate the model, and a rowid lookup after the insert.
- `docs/global-notes/sql.md` still describes the DTO-based storage shape; its "Storage shape" section is superseded by this decision, and the note is otherwise still the reference for schema rules.
- Repositories are hand-written. A generator can later emit the same shape from the model packages.
