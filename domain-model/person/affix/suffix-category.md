# Suffix Category

**Entity**

Use the [Category](category.md) for the details of this type.

## Data

| Name **Data** |
| - |
| Generational |
| Academic Degree |

The list of suffix categories is in [suffix-category.json](suffix-category.json), as an array of suffix category DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. The data loader takes the contents of this file as input and returns a stream of suffix categories, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Generational",
    "description": "..."
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- The Ids in [suffix-category.json](suffix-category.json) were generated once and must never change, so references to a suffix category stay valid.
