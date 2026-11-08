# Ethnicity

**Entity**

An ethnicity, named for the region a people comes from.

## Programmatic Information

Properties

- Id
    -   desc: The unique identifier of the ethnicity
        type: [Id](/domain-model/id/id.md)
        validation:
            - call the validation on the Id
- Name
    -   desc: The name of the ethnicity
        type: string
        validation:
            - length > 2 and < 50

Operations

## Data

| Name **Data** |
|------|
| Africa |
| Europe |
| Middle East |
| South Asia |
| East Asia |
| Southeast Asia |
| Indigenous peoples of the Americas |
| Oceania |

The list of ethnicities is in [ethnicity.json](ethnicity.json), as an array of ethnicity DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. The data loader takes the contents of this file as input and returns a stream of ethnicities, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Africa"
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- Ethnicity is an **Entity** without a natural key, so every row in the data has an `Id`. The Ids in [ethnicity.json](ethnicity.json) were generated once and must never change, so references to an ethnicity stay valid.
