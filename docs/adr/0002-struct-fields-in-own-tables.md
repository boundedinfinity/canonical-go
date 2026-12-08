# Struct fields are stored in their own tables

A field whose type is a `canonical-struct` (e.g. a Date Range, or a Body Measurement with nested Lengths) is stored in its own child table, `<owner>__<field>`, with a `rowid` and an `owner_rowid` foreign key. It is not flattened into prefixed columns on the owner's table, and not stored as a single `Representation` string or JSON column, though structs have no identity of their own. A separate table keeps every struct-valued field shaped like the list tables. It stores an absent optional struct as "no row", distinct from a present struct with every field empty. It gives references inside a struct (e.g. a Length's Unit) a normal foreign key. Only 21 of the 26 structs have a `Representation` at all, and JSON columns behave differently in each dialect.

## Consequences

- Reading or writing an entity touches one table per struct field, recursively. Body Measurement alone is about eleven tables, and loading it takes that many joins or queries.
- Chained `__` names grow long, so the generator checks them against each dialect's identifier limit.
