# Natural Key

Most [canonical-entities](canonical-entity.md) are identified by a generated
[ID](/docs/id/id.md). Some concepts are already identified by a well-known,
unique code, such as the ISO 3166 alpha-2 code of a country (`US`). Generating an
ID for these would only add a second identifier that has to be kept in sync with
the first.

A canonical-entity has a **natural key** when its `## Identity` section names a
canonical-primitive other than [ID](/docs/id/id.md), one that has no
`## Generation` section, because its values come from the real world. For example, with a hypothetical alpha-2 code spec:

```markdown
## Identity

[ISO 3166-1 Alpha-2 Code](/docs/specifications/iso/iso-3166-1-alpha-2.md)
```

No current spec uses a natural key. Every canonical-entity in
`canonical-entities` uses [ID](/docs/id/id.md), Country included. These rules
apply when one does.

## Rules

- **The key is the `id` field.** Like every canonical-entity, the model has an
  `id` field, typed by its `## Identity` value. There is no separately named key
  field, and no generated ID beside it.
- **Unique and stable.** The natural key must be unique across every instance of
  the model and must never change. If the real-world code changes, that is a new
  instance (the spec may record the old code in a field such as
  `Previous Code`).
- **Required.** The `id` field is always required. Its format is fully defined by
  the identity value's own validation.
- **No generation.** Inserting a model with a natural key never assigns an `id`.
  A missing key is a validation error.
- **SQL.** The unique `id` column described in [SQL generation](sql.md) holds
  the natural key's value instead of a generated ID. The `rowid` internal key is
  unchanged.
- **DTO.** In a [DTO](dto.md), a reference to a model with a natural key holds
  that model's `id`, the natural key's value. For example, a reference to a
  Country holds `"US"`.
- **Lookup.** Looking a model up "by id" means looking it up by its natural key.
