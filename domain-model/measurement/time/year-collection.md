# Year Collection

**Entity**

A set of years, e.g. the years a festival was held: 2019, and 2022 through 2025.

## Programmatic Information

Stores a list of [Year](year.md) entities.

Properties: 
    - Id
        type: [Id](/domain-model/id/id.md)
        desc: The unique identifier of the year collection.
        validation:
            - call the validation on the ID
    - Years
        type: list of [Year](year.md)
        desc: The years in the set, in order (earliest first). May be empty.
        validation:
            - call the validation on each Year
            - must not contain the same year more than once
Operations:
    - AddYear:
        inputs: 
            - [Year](year.md)
        outputs:
            - error
        desc: >
            Adds the year to `Years`, keeping order. Adding a year that is already present does nothing.
            Returns an error if the year is invalid.
    - AddRange:
        inputs: 
            - [Year](year.md) (start)
            - [Year](year.md) (end)
        outputs:
            - error
        desc: >
            Adds every year from start to end, inclusive, as with `AddYear`.
            Returns an error, and adds nothing, if either year is invalid or start comes after end.
    - Before:
        inputs:
            - [Year](year.md)
        outputs:
            - boolean
        desc: >
            Returns true if the year comes before every year in `Years`, in order (earliest first), false otherwise.
            Always false when `Years` is empty or the year is invalid.
    - After:
        inputs:
            - [Year](year.md)
        outputs:
            - boolean
        desc: >
            Returns true if the year comes after every year in `Years`, in order (earliest first), false otherwise.
            Always false when `Years` is empty or the year is invalid.

## Validation

- `Years` must not contain the same year more than once.

## Notes

- Example: a festival held in 2019, and 2022 through 2025, is `AddYear(2019)` then `AddRange(2022, 2025)`.
- The years are a set: adding the same year twice, or adding overlapping ranges, stores each year once.
- Unlike days of the week, months, hours, and quarters, years do not repeat, so `AddRange` does not wrap: a start after the end is an error.
- Every year in a range is stored, so a range spanning many years stores that many entries. Use a [Year Range](year-range.md) for a long or open-ended span.
