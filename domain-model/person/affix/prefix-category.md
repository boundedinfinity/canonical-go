# Prefix Category

**Entity**

Use the [Category](category.md) for the details of this type.

## Data

| Name **Data** |
| - |
| Common |
| Honorific |

The list of prefix categories is in [prefix-category.json](prefix-category.json), as an array of prefix category DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. The data loader takes the contents of this file as input and returns a stream of prefix categories, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Common",
    "description": "..."
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- The Ids in [prefix-category.json](prefix-category.json) were generated once and must never change, so references to a prefix category stay valid.
