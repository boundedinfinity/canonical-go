# Age

**Entity**

**Natural Key**: `Name`

A named historical age or era, such as the Stone Age, Bronze Age, or Middle Ages, and the years it spans.

## Programmatic Information

- Name
    type: string
    desc: The English name of the age (e.g. `Bronze Age`). This is the model's natural key.
    validation:
        - length >= 1 and <= 100
- Range
    type: [Year Range](year-range.md)
    desc: The years the age spans. A missing start or end means the age is open at that end.
    validation:
        - call the validation on the Year Range
        - must have a `Start`, an `End`, or both

## Validation

- All required fields (see above) must be present.
- `Name` length must be >= 1 and <= 100.
- `Range` must have a `Start`, an `End`, or both.

## Lookup

An age can be looked up by name or by year. Every name comparison ignores case.

- **Get** finds the single age whose `Name` equals the search term.
- **Find** returns the result of **Get** if there is one. Otherwise it returns every age whose `Name` contains the search term. It may return several ages, or none.
- **During** returns every age whose `Range` contains the given [Year](year.md). Ages overlap, so it may return several ages (e.g. year 0 is in both the Iron Age and Classical Antiquity), or none.

## Data

The list of ages is in [age.json](age.json), as an array of age DTOs (see [DTO](/domain-model/global-notes/dto.md)) sorted by start year, with an age that has no start first:

```json
{
    "name": "Bronze Age",
    "range": {
        "start": -3000,
        "end": -1200
    }
}
```

Across the data set, `Name` is unique.

## Notes

- Years use ISO 8601 numbering, so negative years are BC shifted by one (year -3000 is 3001 BC). The boundaries of prehistoric ages are approximate, so the data keeps the round numbers from the legacy implementation.
- Ranges are inclusive at both ends, so an age that ends in the year another starts shares that year with it (e.g. year -10000 is in both the Paleolithic and the Mesolithic).
- Many ages are regional; the data describes their usual span in European history.
- The data was extracted from the legacy implementation in `z_idiomatic/measurement/time/age.go`. "Pre Historic" is spelled "Prehistoric", and the Contemporary Era, which the legacy data ended at the year 3000, has no end.
