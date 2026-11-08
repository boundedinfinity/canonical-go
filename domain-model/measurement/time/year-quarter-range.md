# Year Quarter Range

**Entity**

A year quarter entity stores a range of Year Quarter entities, e.g. 2026-Q2 through 2028-Q1

## Programmatic Information

Stores a range of [Year Quarter](year-quarter.md) entities.

Properties: 
    - Id
        type: [Id](/domain-model/id/id.md)
        desc: The unique identifier of the year quarter range.
        validation:
            - call the validation on the ID
    - Start
        type: [Year Quarter](year-quarter.md)
        desc: The start Year Quarter
        validation:
            - call the validation on the Year Quarter
    - End
        type: [Year Quarter](year-quarter.md)
        desc: The end Year Quarter
        validation:
            - call the validation on the Year Quarter
Operations:
    - Contains:
        inputs: 
            - [Year Quarter](year-quarter.md)
        outputs:
            - boolean
        desc: Returns true if the range contains Year Quarter, between the start and end properties inclusive of both, false otherwise.
    - Before:
        inputs: 
            - [Year Quarter](year-quarter.md)
        outputs:
            - boolean
        desc: Returns true if Year Quarter is strictly before the start property, false otherwise.
    - After:
        inputs: 
            - [Year Quarter](year-quarter.md)
        outputs:
            - boolean
        desc: Returns true if Year Quarter is strictly after the end property, false otherwise.
    - Overlaps:
        inputs:
            - [Year Quarter Range](year-quarter-range.md)
        outputs:
            - boolean
        desc: >
            Returns true if the input shares at least one Year Quarter with this range, false otherwise.
            Bounds are inclusive, so ranges that only touch at an endpoint overlap.

## Validation

- All required fields (see above) must be present.
- `Start` must be <= `End`, comparing with Year Quarter's `Compare`. A range where `Start` equals `End` is a single quarter.

## Notes

- For any Year Quarter, exactly one of `Before`, `Contains`, and `After` is true.
- Because each end includes its year, a range can cross into later years: 2026-Q2 to 2028-Q1 covers 2026-Q2, 2026-Q3, 2026-Q4, all of 2027, and 2028-Q1. Unlike a [Quarter Range](quarter-range.md), it never needs to wrap.
