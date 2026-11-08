# Hour Of Day Collection

**Entity**

A set of hours of the day, e.g. the hours a service is staffed: 9 through 11, and 13 through 16.

## Programmatic Information

Stores a list of [Hour Of Day](hour-of-day.md) entities.

Properties: 
    - Id
        type: [Id](/domain-model/id/id.md)
        desc: The unique identifier of the hour of day collection.
        validation:
            - call the validation on the ID
    - Hours
        type: list of [Hour Of Day](hour-of-day.md)
        desc: The hours in the set, in order (0 first). May be empty.
        validation:
            - call the validation on each Hour Of Day
            - must not contain the same hour more than once
Operations:
    - AddHour:
        inputs: 
            - [Hour Of Day](hour-of-day.md)
        outputs:
            - error
        desc: >
            Adds the hour to `Hours`, keeping order. Adding an hour that is already present does nothing.
            Returns an error if the hour is invalid.
    - AddRange:
        inputs: 
            - [Hour Of Day](hour-of-day.md) (start)
            - [Hour Of Day](hour-of-day.md) (end)
        outputs:
            - error
        desc: >
            Adds every hour from start to end, inclusive, as with `AddHour`. If start comes after end, the
            range wraps past midnight: 22 to 1 adds 22, 23, 0, and 1.
            Returns an error, and adds nothing, if either hour is invalid.
    - Before:
        inputs:
            - [Hour Of Day](hour-of-day.md)
        outputs:
            - boolean
        desc: >
            Returns true if the hour comes before every hour in `Hours`, in order (0 first), false otherwise.
            Always false when `Hours` is empty or the hour is invalid.
    - After:
        inputs:
            - [Hour Of Day](hour-of-day.md)
        outputs:
            - boolean
        desc: >
            Returns true if the hour comes after every hour in `Hours`, in order (0 first), false otherwise.
            Always false when `Hours` is empty or the hour is invalid.

## Validation

- `Hours` must not contain the same hour more than once.

## Notes

- Example: staffed hours of 9 through 11, and 13 through 16, are `AddRange(9, 11)` then `AddRange(13, 16)`, leaving out the lunch hour 12.
- The hours are a set: adding the same hour twice, or adding overlapping ranges, stores each hour once.
- Unlike an [Hour Of Day Range](hour-of-day-range.md), a collection can have gaps and can include hours on both sides of midnight.
- `Before` and `After` compare in order (0 first) and do not wrap: after `AddRange(22, 1)` the hours are 0, 1, 22, and 23, so no hour is before or after them.
