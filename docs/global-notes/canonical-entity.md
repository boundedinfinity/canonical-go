# Canonical Entity

A **canonical-entity** is a spec whose `## Shape` section has
`Kind: canonical-entity`. It is a canonical-struct (several named fields) that
also has an identity. The other two kinds, canonical-struct and
canonical-primitive, have no identity of their own.

## Identity

Every canonical-entity has an `id` field. Its type is the value named in the
spec's `## Identity` section:

- Usually that is [ID](/docs/id/id.md), a generated UUID.
- If it is some other canonical-primitive with no `## Generation` section
  (e.g. an ISO alpha-2 country code), the entity has a
  [Natural Key](natural-key.md), and `id` holds that code.

The `id` field is always required, and its rules are the identity value's own
rules.

## Reading specs

- Links in specs that start with `/docs/` are rooted at the `canonical-entities`
  repo, e.g. [ID](/docs/id/id.md) is `canonical-entities/docs/id/id.md`. A link
  without a leading `/` is relative to the spec's own folder.
- Ignore anything that is commented out. Comments are notes for future
  specifications.

## JSON

[JSON serialization](json.md) covers JSON tags: kebab-case field names, and
optional fields omitted when empty.

## SQL

[SQL generation](sql.md) covers SQL generation: a `rowid` internal key plus a
unique `id` column for every canonical-entity, and child tables for its struct
fields and lists.

## DTO

[Data Transfer Object](dto.md) covers the DTO every canonical-entity gets: the
same fields as the model, except that every reference to another
canonical-entity, at any depth, holds that entity's `id` value instead.

## Data

A **data set** is a JSON data file that a canonical-entity spec links under its
`### References` (e.g. `iso-8559-1.json`). Each data set gets a **parser**:

- **Input:** the JSON data, as a language-appropriate byte array or string. The
  data is passed in, never hard-coded in the parser.
- **Output:** a stream of the entity's DTOs, one per record. In Go the stream is
  a channel.
- **References** are left as `id` values. The parser doesn't resolve them, since
  that needs the referenced data, which is handled elsewhere.

The [SQL load function](sql.md#data-sets) is built on top of the parser. It
feeds the package's embedded copy of the JSON through the parser and stores each
DTO.

## Related notes

- [Natural Key](natural-key.md) covers canonical-entities whose identity is an
  existing unique code instead of a generated [ID](/docs/id/id.md).
