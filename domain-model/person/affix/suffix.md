# Suffix

**Entity**

Use the [affix](affix.md) for the details of this type.

Use the [Suffix Category](suffix-category.md)

## Data

| Name **Data** | Abbreviations | Category |
| - | - | - |
| Junior | Jr. | Generational |
| Bachelor of Arts | BA, AB | Academic Degree |
| Bachelor of Science | BS, B.Sc., SB, ScB | Academic Degree |
| Master of Business Administration | MBA | Academic Degree |
| Master of Economics | MS, MEc, MEcon, MA | Academic Degree |

The list of suffixes is in [suffix.json](suffix.json), as an array of suffix DTOs (see [DTO](/domain-model/global-notes/dto.md)) in the order of the table above. Each `category` holds the Id of a [Suffix Category](suffix-category.md) from [suffix-category.json](suffix-category.json). The data loader takes the contents of this file as input and returns a stream of suffix DTOs, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Junior",
    "abbreviations": ["Jr."],
    "category": "<the Id of the Generational suffix category>"
}
```

Across the data set, `Id` and `Name` are each unique.

## Notes

- Ported from the legacy `z_idiomatic/person/affix/suffix.data.yaml`. The legacy Ids are kept (lower-cased) and must never change, so references to a suffix stay valid.
- The legacy data used both `text` and `title` for the name; both map to `Name`. The legacy `reference` URLs have no matching field in [Affix](affix.md), so they were dropped:
    - Master of Business Administration: https://en.wikipedia.org/wiki/Master_of_Business_Administration
    - Master of Economics: https://en.wikipedia.org/wiki/Master_of_Economics
- The legacy data had no categories. The Generational / Academic Degree split was added so every suffix has the required `Category`.
