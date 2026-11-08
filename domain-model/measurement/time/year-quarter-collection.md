# Year Quarter Collection

**Entity**

A set of quarters of specific years, e.g. the quarters a project was funded: 2025-Q4, and 2026-Q2 through 2027-Q1.

## Programmatic Information

Stores a list of [Year Quarter](year-quarter.md) entities.

Properties: 
    - Id
        type: [Id](/domain-model/id/id.md)
        desc: The unique identifier of the year quarter collection.
        validation:
            - call the validation on the ID
    - YearQuarters
        type: list of [Year Quarter](year-quarter.md)
        desc: The year quarters in the set, in order (earliest first). May be empty.
        validation:
            - call the validation on each Year Quarter
            - must not contain the same year quarter more than once
Operations:
    - AddYearQuarter:
        inputs: 
            - [Year Quarter](year-quarter.md)
        outputs:
            - error
        desc: >
            Adds the year quarter to `YearQuarters`, keeping order. Adding a year quarter that is already present
            does nothing. Returns an error if the year quarter is invalid.
    - AddRange:
        inputs: 
            - [Year Quarter](year-quarter.md) (start)
            - [Year Quarter](year-quarter.md) (end)
        outputs:
            - error
        desc: >
            Adds every year quarter from start to end, inclusive, as with `AddYearQuarter`. After Q4 comes Q1
            of the next year: 2026-Q3 to 2027-Q1 adds 2026-Q3, 2026-Q4, and 2027-Q1.
            Returns an error, and adds nothing, if either year quarter is invalid or start comes after end.
    - Before:
        inputs:
            - [Year Quarter](year-quarter.md)
        outputs:
            - boolean
        desc: >
            Returns true if the year quarter comes before every year quarter in `YearQuarters`, in order (earliest first), false otherwise.
            Always false when `YearQuarters` is empty or the year quarter is invalid.
    - After:
        inputs:
            - [Year Quarter](year-quarter.md)
        outputs:
            - boolean
        desc: >
            Returns true if the year quarter comes after every year quarter in `YearQuarters`, in order (earliest first), false otherwise.
            Always false when `YearQuarters` is empty or the year quarter is invalid.

## Validation

- `YearQuarters` must not contain the same year quarter more than once.

## Notes

- Example: funding in 2025-Q4, and 2026-Q2 through 2027-Q1, is `AddYearQuarter(2025-Q4)` then `AddRange(2026-Q2, 2027-Q1)`.
- The year quarters are a set: adding the same year quarter twice, or adding overlapping ranges, stores each year quarter once.
- Like a [Year Collection](year-collection.md), year quarters do not repeat, so `AddRange` does not wrap: a start after the end is an error.
- Every year quarter in a range is stored, so a range spanning many years stores four entries per year. Use a [Year Quarter Range](year-quarter-range.md) for a long span.
