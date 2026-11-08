# Quarter Collection

**Entity**

A set of quarters of the year, e.g. the quarters a report is published in: Q1 and Q3.

## Programmatic Information

Stores a list of [Quarter](quarter.md) entities.

Properties: 
    - Id
        type: [Id](/domain-model/id/id.md)
        desc: The unique identifier of the quarter collection.
        validation:
            - call the validation on the ID
    - Quarters
        type: list of [Quarter](quarter.md)
        desc: The quarters in the set, in order (Q1 first). May be empty.
        validation:
            - call the validation on each Quarter
            - must not contain the same quarter more than once
Operations:
    - AddQuarter:
        inputs: 
            - [Quarter](quarter.md)
        outputs:
            - error
        desc: >
            Adds the quarter to `Quarters`, keeping order. Adding a quarter that is already present does nothing.
            Returns an error if the quarter is invalid.
    - AddRange:
        inputs: 
            - [Quarter](quarter.md) (start)
            - [Quarter](quarter.md) (end)
        outputs:
            - error
        desc: >
            Adds every quarter from start to end, inclusive, as with `AddQuarter`. If start comes after end, the
            range wraps past Q4: Q4 to Q1 adds Q4 and Q1.
            Returns an error, and adds nothing, if either quarter is invalid.
    - Before:
        inputs:
            - [Quarter](quarter.md)
        outputs:
            - boolean
        desc: >
            Returns true if the quarter comes before every quarter in `Quarters`, in order (Q1 first), false otherwise.
            Always false when `Quarters` is empty or the quarter is invalid.
    - After:
        inputs:
            - [Quarter](quarter.md)
        outputs:
            - boolean
        desc: >
            Returns true if the quarter comes after every quarter in `Quarters`, in order (Q1 first), false otherwise.
            Always false when `Quarters` is empty or the quarter is invalid.

## Validation

- `Quarters` must not contain the same quarter more than once.

## Notes

- Example: a report published in Q1 and Q3 is `AddQuarter(Q1)` then `AddQuarter(Q3)`.
- The quarters are a set: adding the same quarter twice, or adding overlapping ranges, stores each quarter once.
- Unlike a [Quarter Range](quarter-range.md), a collection can have gaps and can wrap past Q4.
- `Before` and `After` compare in order (Q1 first) and do not wrap: after `AddRange(Q4, Q1)` the quarters are Q1 and Q4, so no quarter is before or after them.
