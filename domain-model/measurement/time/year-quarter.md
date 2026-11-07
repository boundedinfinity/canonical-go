# Year Quarter

A calendar quarter of a specific year, e.g. the second quarter of 2026

## Programmatic Information

Combines a [Year](year.md) and a [Quarter](quarter.md).

- Year Quarter
    type: string
    desc: The year and quarter, written `<year>-Q<quarter>`, e.g. "2026-Q2" or "-500-Q1".
    validation:
        - must be a year, a `-`, then a quarter name

Components:
    - Year
        type: [Year](year.md)
        validation:
            - call the validation on the Year
    - Quarter
        type: [Quarter](quarter.md)
        validation:
            - call the validation on the Quarter

Operations:
    - Compare:
        inputs:
            - [Year Quarter](year-quarter.md)
        outputs:
            - integer
        desc: >
            Returns -1, 0, or 1 as this Year Quarter comes before, is the same as, or comes after the input,
            comparing by `Year` and then by `Quarter`.

## Notes

- Serialize as the string form (e.g. "2026-Q2"). Parsing also accepts a lowercase `q` ("2026-q2"), and the year follows [Year](year.md) text rules (a leading `-` for negative years, no `+`), but nothing else is accepted ("2026Q2", "2026 Q2", "Q2-2026", "2026-2").
- There is no zero Year Quarter: its Quarter must be set, so an unset Year Quarter fails validation.
- A Year Quarter can be built from a native date or date-time; the year and quarter are taken in that value's own time offset.
- These are calendar quarters, as in [Quarter](quarter.md).
- The language's string representation (e.g. Go's `String()`) is the string form, e.g. "2026-Q2".
