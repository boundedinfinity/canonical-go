# Name Range

**Entity**

This is a [Name](name.md) and [Date](/domain-model/measurement/time/date.md) container.

## Programmatic Information

Properties:

- Id
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the name range.
    validation:
        - call the validation on the ID
- Name:
    type: [Name](name.md)
    desc: The name.
    validation:
        - call the validation on the Name
- Range:
    type: [Date Range](/domain-model/measurement/time/date-range.md)
    optional: true
    desc: The dates the name was used. When not present, the dates are not known or the name is still in use.
    validation:
        - if present, call the validation on the Date Range

Operations:

## Validation

- All required fields (see above) must be present.

## Notes

- A [Date Range](/domain-model/measurement/time/date-range.md) needs both a start and an end, so a name that is still in use (such as a person's current name) has no `Range`.
