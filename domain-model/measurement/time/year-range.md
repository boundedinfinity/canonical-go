# Year Range

A year entity stores a range of Year entities, which may be open at either end

## Programmatic Information

Stores a range of [Year](year.md) entities.

Properties: 
    - Start
        type: [Year](year.md)
        optional: true
        desc: The start Year. When not present, the range has no start (it extends into the past without limit).
        validation:
            - if present, call the validation on the Year
    - End
        type: [Year](year.md)
        optional: true
        desc: The end Year. When not present, the range has no end (it is ongoing).
        validation:
            - if present, call the validation on the Year
Operations:
    - Contains:
        inputs: 
            - [Year](year.md)
        outputs:
            - boolean
        desc: Returns true if the range contains Year, between the start and end properties inclusive of both, false otherwise.
    - Before:
        inputs: 
            - [Year](year.md)
        outputs:
            - boolean
        desc: Returns true if Year is strictly before the start property, false otherwise. Always false when there is no start.
    - After:
        inputs: 
            - [Year](year.md)
        outputs:
            - boolean
        desc: Returns true if Year is strictly after the end property, false otherwise. Always false when there is no end.
    - Overlaps:
        inputs:
            - [Year Range](year-range.md)
        outputs:
            - boolean
        desc: >
            Returns true if the input shares at least one Year with this range, false otherwise.
            Bounds are inclusive, so ranges that only touch at an endpoint overlap. A missing end
            extends without limit, so two ranges with no end always overlap.

## Validation

- If both are present, `Start` must be <= `End`. A range where `Start` equals `End` is a single year.

## Notes

- For any Year, exactly one of `Before`, `Contains`, and `After` is true.
- Unlike the other ranges, both ends are optional, because historical periods are often open-ended (e.g. one that is still ongoing). A range with neither end contains every year.
- The data was based on the legacy implementation `z_idiomatic/measurement/time/year-range.go` (removed in commit `1cc382e`), whose `Start` and `End` were required.
