# SQL generation

How generated code stores the canonical models in a relational database: the
tables each model gets, how each value becomes a column, and the code that
reads and writes them.

## Scope

- **Databases:** relational only, in three dialects: [SQLite](https://www.sqlite.org/),
  [PostgreSQL](https://www.postgresql.org/), and [MySQL](https://www.mysql.com/) /
  [MariaDB](https://mariadb.org/). Non-relational stores would get their own note.
- **Covered in full:** the schema (the tables and columns for each model) and
  value mapping (how each field is written to and read back from a column).
- **Queries:** only the conventions below. Look a row up by its `id`, and join
  on `rowid`. Filtering and search are not generated yet (see [Find](#find-future)).

The rules in the next sections hold in every dialect. The concrete syntax and
column types for each dialect are in [Dialects](#dialects).

## General rules

### Names

- **Entity tables** (one per canonical-entity) are named from the spec file name, singular, with hyphens
  turned into underscores: `mailing-address.md` → `mailing_address`.
- **Child tables** (struct fields, lists, and lists of references) are named
  `<owner table>__<field>`, with **two** underscores, e.g. `person__names`.
  Nesting chains the names: `person__body_measurement__height`.
- **Columns** are the field name in snake_case: `Release Date` → `release_date`.
- **Quoting:** every table and column name is quoted in generated SQL, using
  the dialect's quote character. That way reserved words such as `end`,
  `position`, `value`, and `order` need no special handling.
- **Length:** if a generated table or column name is longer than the target
  dialect allows, the generator fails with an error naming the spec and field.
  It never truncates or hashes a name, because that could make two names collide.

### What the database enforces

The database enforces only:

- `NOT NULL` for required fields,
- `UNIQUE` constraints,
- foreign keys,
- enumeration values (see [Enumerations](#enumerations)).

Every other rule, including formats (e.g. the [ID](/docs/id/id.md) pattern),
string lengths, and cross-field rules, stays in the generated code's
validation (see [Validation](validation.md)). It runs on every write and on
every read.

### Internal and external keys

Every table has a `rowid` column: an integer primary key the database assigns.
It is the **internal key**:

- Use it in inserts, joins, foreign keys, and any sorting a query doesn't specify.
- It never leaves the database layer. Columns that hold one end in `rowid`
  (`rowid`, `owner_rowid`, `<field>_rowid`, `target_rowid`), so they are easy to spot.

Every entity table also has an `id` column, `UNIQUE NOT NULL`. It is the
**external key** handed to clients and APIs: the string form of the entity's
[ID](/docs/id/id.md), or of its natural key for a model with a
[Natural Key](natural-key.md).

```sql
CREATE TABLE "mailing_address" (
    "rowid" INTEGER PRIMARY KEY,   -- internal key: joins, foreign keys
    "id"    TEXT UNIQUE NOT NULL,  -- external key: handed to clients
    ...                            -- the model's other columns
);
```

## canonical-primitive

### Column type

A primitive is stored as its `Representation` string by default. A dialect can
use a native type instead, but only one that round-trips the value exactly,
with nothing converted or lost. The types for each dialect are in
[Dialects](#dialects).

### Enumerations

An enumeration (a primitive with `Form: enumeration`, e.g. Digit) uses the
dialect's own enum type where there is one. SQLite has none, so there it is
`TEXT` with a `CHECK` listing the allowed values. See
[Dialects](#dialects) for the syntax.

### Values in code

Each language's primitive type converts itself to and from a column value:

- **Writing** passes the primitive's string form as the parameter. A column
  with a native type takes the string through the database's own conversion
  (e.g. PostgreSQL casts `text` to `uuid`).
- **Reading** accepts a string or bytes and validates it like `Parse` does.
  A value that fails validation is an error, not a silently accepted value.

## canonical-struct

A struct has no identity of its own. Even so, each struct field is stored in
**its own table**, not flattened into the owner's columns (see
[ADR 0002](/docs/adr/0002-struct-fields-in-own-tables.md)).

### A single struct field

A field whose type is a struct gets a child table named `<owner table>__<field>`,
which holds:

- `rowid`: the internal key,
- `owner_rowid`: a foreign key to the owner row's `rowid`, `ON DELETE CASCADE`,
- `UNIQUE ("owner_rowid")`, since an owner has at most one,
- one column per field of the struct.

For example, Insurance's `Coverage Period` (a [Date Range](/docs/measurement/time/date-range.md)):

```sql
CREATE TABLE "insurance__coverage_period" (
    "rowid"       INTEGER PRIMARY KEY,
    "owner_rowid" INTEGER NOT NULL REFERENCES "insurance" ("rowid") ON DELETE CASCADE,
    "start"       TEXT,
    "end"         TEXT,
    UNIQUE ("owner_rowid")
);
```

### Optional and required

- An **absent optional** struct has **no row**. So a struct that is present
  with every field empty can be told apart from one that is absent.
- A **required** struct must have a row. The database can't check this, so the
  generated code's validation does.

### Nested structs

A struct field inside a struct follows the same rule. Its table is named by
chaining with `__`, and its `owner_rowid` refers to the parent struct table's
`rowid`. For example, Person → Body Measurement → Height (a
[Length](/docs/measurement/length/length.md), whose Unit is an entity):

```sql
CREATE TABLE "person__body_measurement__height" (
    "rowid"       INTEGER PRIMARY KEY,
    "owner_rowid" INTEGER NOT NULL REFERENCES "person__body_measurement" ("rowid") ON DELETE CASCADE,
    "amount"      REAL NOT NULL,
    "unit_rowid"  INTEGER NOT NULL REFERENCES "length_unit" ("rowid"),
    UNIQUE ("owner_rowid")
);
```

## canonical-entity

### Table

Each entity gets its own table, with the `rowid` and `id` columns described in
[Internal and external keys](#internal-and-external-keys). The table also has
one column per field that holds a primitive or plain value, plus one
`<field>_rowid` column per single reference. Struct fields and lists go in
child tables.

### Assigning IDs

The Nil UUID means "not assigned yet" (see [ID](/docs/id/id.md)). Inserting an
entity whose ID is Nil first assigns a new random ID. So the `id` column never
holds the Nil UUID.

### References to other entities

- **A single reference** is a column on the owner's table named `<field>_rowid`.
  It is a foreign key to the referenced table's `rowid`. A reference to a
  natural-key entity (e.g. a Country) works the same way: it holds the
  referenced row's `rowid`, not the code.
- **A list of references** is a join table named `<owner table>__<field>`,
  with columns `rowid`, `owner_rowid`, `position`, and `target_rowid`, and
  `UNIQUE ("owner_rowid", "position")`. For example, `person__mailing_addresses`.

### Lists of values

A list of primitives, plain values, or structs is a child table named
`<owner table>__<field>`, with columns:

- `rowid`,
- `owner_rowid`, a foreign key to the owner row, `ON DELETE CASCADE`,
- `position`, the element's index in the list, starting at 0,
- `UNIQUE ("owner_rowid", "position")`,
- the element: a single `value` column for a primitive or plain value, or the
  struct's columns for a struct (with its own struct fields in further child tables).

### Deleting

- Rows that **belong to** the deleted row cascade: its struct, list, and join
  table rows (`ON DELETE CASCADE` on `owner_rowid`).
- **References to another entity** restrict. A row can't be deleted while
  another row refers to it (e.g. a Country an address points to).
  `<field>_rowid` and `target_rowid` have no `ON DELETE` action.

## Generated code

The rules below are for Go, the only language implemented so far. The SQL code
is our own generator, built on plain `database/sql`, not an ORM (see
[ADR 0001](/docs/adr/0001-own-sql-generator.md)). It may move into a separate
package later.

### Files

- Each entity gets a generated `lang/go/<path>/<model>-sql.go` next to its model
  and DTO, with tests in `<model>-sql_test.go`. It holds:
    - the DDL for each dialect: the entity's table, plus its struct, list, and
      join tables, and any enum types,
    - the operations below,
    - for a data set, its load function.
- `lang/go/database` holds what every model's SQL code shares:
    - a `Dialect` type covering placeholders, the quote character, the internal
      key syntax, enum DDL, upsert syntax, and name-length limits,
    - helpers for running a group of statements in one transaction.
- `lang/go/database/load` holds load-all (see [Data sets](#data-sets)). It
  lives outside `database` because it imports every data-set package, and
  those import `database`. (open: where load-all finally lives is still to be decided.)

### Storage shape

The generated code reads and writes each entity's
[DTO](dto.md), not the full model:

- The DTO already holds references as IDs. **Writing** turns each one into a
  `rowid` with a subquery: `(SELECT "rowid" FROM "<table>" WHERE "id" = ?)`.
  Referenced entities must already be stored.
- **Reading** returns the DTO. Callers rebuild the full model with the DTO's
  existing `ToModel(resolvers...)`.

### Operations

Each entity gets:

- **CreateTables**: creates the entity's tables (and enum types) for one dialect.
- **Insert**: assigns a random ID if the ID is Nil, then writes the row and
  all its struct, list, and join rows in one transaction.
- **Update**: rewrites the row by `id`, then deletes and re-inserts its struct,
  list, and join rows, in one transaction.
- **Upsert**: inserts, or updates by `id` if the row already exists. Used to
  load data sets.
- **Get**: reads the row and all its child rows by `id`.
- **Delete**: deletes the row by `id`. Its own rows cascade, and references to
  it restrict.

### Find (future)

Filtering and search are not generated yet. When they are, `Find` will take
the [query](/lang/go/query) types (`StringQuery`, `IntegerQuery`, `FloatQuery`)
for each field as its filter.

## Data sets

A canonical-entity whose spec links a JSON data file (a **data set**, see
[Data](canonical-entity.md#data)) gets a **load function**, e.g. Country, ISO
3166-2 subdivisions, the measurement units. It feeds the JSON data the package
embeds through the data set's parser, and writes each DTO through **Upsert**:

- It inserts new records and updates existing ones by `id`, so running it again
  refreshes the data instead of failing on duplicates.
- It never deletes. A row that is no longer in the data stays, because other
  rows may refer to it. Removing one is a deliberate, manual step.

**Load-all** runs every load function in dependency order: a data set's
referenced data sets load first (Country before Subdivision, Length Unit before
anything that holds a Length). Callers don't need to know the order.

## Schema changes

`CreateTables` uses `CREATE TABLE IF NOT EXISTS` and creates enum types only if
they are missing. There are no migrations yet. A spec change that alters a
table is handled by hand for now. (open: migration details are still to be decided.)

## Tests

- Tests always run against SQLite, using the pure-Go driver
  [`modernc.org/sqlite`](https://pkg.go.dev/modernc.org/sqlite), so
  `go test ./lang/...` needs no setup.
- PostgreSQL tests run when `CANONICAL_POSTGRES_DSN` is set, using
  [`pgx`](https://github.com/jackc/pgx). MySQL tests run when
  `CANONICAL_MYSQL_DSN` is set, using
  [`go-sql-driver/mysql`](https://github.com/go-sql-driver/mysql).
- (open: more test details are still to be decided.)

## Dialects

### SQLite

- **Internal key:** `"rowid" INTEGER PRIMARY KEY`. This column becomes an alias
  for SQLite's built-in rowid.
- **Placeholders:** `?`
- **Quote character:** `"`
- **Upsert:** `INSERT ... ON CONFLICT ("id") DO UPDATE SET "col" = excluded."col"`
  (SQLite 3.24 or later).
- **Enumerations:** `TEXT` with `CHECK ("col" IN ('A', 'B', ...))`.
- **Foreign keys:** off by default. Every connection must run
  `PRAGMA foreign_keys = ON`, or cascades and restricts are ignored.
- **Name length:** no practical limit.

### PostgreSQL

- **Internal key:** `"rowid" BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY`.
  Foreign keys to it are `BIGINT`.
- **Placeholders:** `$1`, `$2`, ...
- **Quote character:** `"`
- **Upsert:** `INSERT ... ON CONFLICT ("id") DO UPDATE SET "col" = EXCLUDED."col"`.
- **Enumerations:** a named type, from the spec's file name:
  `CREATE TYPE "digit" AS ENUM ('0', '1', ...)`. `CREATE TYPE` has no
  `IF NOT EXISTS`, so `CreateTables` checks `pg_type` first.
- **Name length:** 63 bytes. Longer names are cut off silently, so the generator
  checks them (see [Names](#names)).

### MySQL / MariaDB

- **Internal key:** `` `rowid` BIGINT AUTO_INCREMENT PRIMARY KEY ``. Foreign
  keys to it are `BIGINT`.
- **Placeholders:** `?`
- **Quote character:** `` ` `` (the code doesn't assume the `ANSI_QUOTES` mode).
- **Upsert:** `` INSERT ... ON DUPLICATE KEY UPDATE `col` = VALUES(`col`) ``.
  `VALUES()` works in both MySQL and MariaDB, although MySQL 8.0.20 and later
  deprecate it.
- **Enumerations:** an inline column type: `ENUM('A', 'B', ...)`.
- **Foreign keys:** require the InnoDB engine (the default).
- **Name length:** 64 characters.

### Column types

Primitives (see [canonical-primitive](#canonical-primitive)):

| Primitive | SQLite | PostgreSQL | MySQL / MariaDB |
|---|---|---|---|
| [ID](/docs/id/id.md) | `TEXT` | `UUID` | `CHAR(36)` |
| [Date](/docs/measurement/time/date.md) | `TEXT` | `DATE` | `DATE` |
| [Date Time](/docs/measurement/time/date-time.md) | `TEXT` | `TEXT` | `VARCHAR(64)` |
| [Time](/docs/measurement/time/time.md), [Partial Time](/docs/measurement/time/partial-time.md), [Duration](/docs/measurement/time/duration.md) | `TEXT` | `TEXT` | `VARCHAR(64)` |
| [URI](/docs/id/uniform-resource-identifier.md), [URL](/docs/location/url/url.md), [Description](/docs/util/description.md) | `TEXT` | `TEXT` | `TEXT` |

Date Time is a string everywhere. PostgreSQL's `TIMESTAMPTZ` converts the value
to UTC and drops its original offset, and MySQL's `DATETIME` has no zone at
all. MySQL's usual UUID storage, `BINARY(16)`, doesn't read back as the string
form. A primitive added later is `TEXT` (or `VARCHAR(n)` in MySQL, per the
string rule below) until a native type is shown to round-trip it exactly.

Plain field types:

| Type | SQLite | PostgreSQL | MySQL / MariaDB |
|---|---|---|---|
| string | `TEXT` | `TEXT` | `VARCHAR(n)` when the spec gives a max length `n`, otherwise `TEXT`; `VARCHAR(255)` for a unique string with no max length |
| integer | `INTEGER` | `BIGINT` | `BIGINT` |
| float | `REAL` | `DOUBLE PRECISION` | `DOUBLE` |
| bool | `INTEGER` (0 or 1) | `BOOLEAN` | `BOOLEAN` |

MySQL can't put `UNIQUE` on a `TEXT` column without a prefix length, hence the
`VARCHAR` rule for strings.
