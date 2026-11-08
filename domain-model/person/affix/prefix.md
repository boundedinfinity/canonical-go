# Prefix

**Entity**

Use the [affix](affix.md) for the details of this type.

Use the [Prefix Category](prefix-category.md)

## Data

| Name **Data** | Abbreviations | Category |
| - | - | - |
| Mister | Mr. | Common |
| Mistress | Miss | Common |
| Missus | Mrs | Common |
| Miss or Mrs | Ms, Ms. | Common |
| Master | | Common |
| Sir | | Honorific |
| Madam | | Honorific |
| Dame | | Honorific |

The list of prefixes is in [prefix.json](prefix.json), as an array of prefix DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. Each `category` holds the Id of a [Prefix Category](prefix-category.md) from [prefix-category.json](prefix-category.json). The data loader takes the contents of this file as input and returns a stream of prefix DTOs, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Mister",
    "abbreviations": ["Mr."],
    "description": "A title used before a surname or full name ...",
    "category": "<the Id of the Common prefix category>"
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- Ported from the legacy `z_idiomatic/person/affix/prefix.data.yaml`. The legacy Ids are kept (lower-cased) and must never change, so references to a prefix stay valid.
- The legacy `parsable` and `default-format` fields have no matching field in [Affix](affix.md), so they were dropped.
- The legacy data had no categories. The Common / Honorific split was added so every prefix has the required `Category`.
