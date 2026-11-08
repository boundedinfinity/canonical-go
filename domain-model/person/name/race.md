# Race

**Entity**

A race.

## Programmatic Information

Properties

- Id
    -   desc: The unique identifier of the race
        type: [Id](/domain-model/id/id.md)
        validation:
            - call the validation on the Id
- Name
    -   desc: The name of the race
        type: string
        validation:
            - length > 2 and < 50

Operations

## Data

| Name **Data** |
| - |
|White|
|Black or African American|
|Asian|
|American Indian or Alaska Native|
|Native Hawaiian or Other Pacific Islander|
|Middle Eastern or North African|
|Multiracial|
|Other|

The list of races is in [race.json](race.json), as an array of race DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. The data loader takes the contents of this file as input and returns a stream of races, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "White"
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- Race is an **Entity** without a natural key, so every row in the data has an `Id`. The Ids in [race.json](race.json) were generated once and must never change, so references to a race stay valid.
