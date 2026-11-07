# Entity

Any model marked with **Entity** must include an [Id](../id/id.md) property, unless it is identified by a [Natural Key](natural-key.md) instead.

## JSON

[JSON serialization](json.md) covers JSON tags: kebab-case field names, omitted when empty.

## SQL

[SQL generation](sqlite.md) covers SQL generation: a rowid primary key plus a unique `id` column for every **Entity**.

## DTO

[Data Transfer Object](dto.md) covers the DTO every **Entity** gets: the same fields as the model, except that a field holding another **Entity** holds that model's Id (or natural key) instead.

## Related notes

- [Natural Key](natural-key.md) covers **Entities** identified by an existing unique code instead of a generated Id.
