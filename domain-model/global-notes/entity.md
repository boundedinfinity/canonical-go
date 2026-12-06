# Entity

Any model marked with **Entity** must include an [Id](/domain-model/id/id.md) property, unless it is identified by a [Natural Key](natural-key.md) instead.

I want references to be rooted a the project root.  Instead of having a relative linke like [Id](../id/id.md) create a link like [Id](/domain-model/id/id.md), unless the referenced model is in the same directory as the current entity document.

Ignore anything that is commented out. Anything in comments are notes for future specifications.

## JSON

[JSON serialization](json.md) covers JSON tags: kebab-case field names, omitted when empty.

## SQL

[SQL generation](sqlite.md) covers SQL generation: a rowid primary key plus a unique `id` column for every **Entity**.

## DTO

[Data Transfer Object](dto.md) covers the DTO every **Entity** gets: the same fields as the model, except that a field holding another **Entity** holds that model's Id (or natural key) instead.

## Data

If any table or list is marked with **Data** uses this to create a JSON file with this data, and a loader function.
The data loader function should just read the .json data file and return a stream of entities or entity DTOs (if separate from the entity).

For go the stream should be represented as a channel entities or entity DTOs.

If the entity references another entity, do not implement any connection here.  This will be handled elseware.

The input to the loader function should be a language appropriate byte array or string. The JSON input data needs to be provided to the loader, and not hard coded in the loader file.

## Related notes

- [Natural Key](natural-key.md) covers **Entities** identified by an existing unique code instead of a generated Id.
