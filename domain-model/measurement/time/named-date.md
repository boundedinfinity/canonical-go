# Named Date

**Entity**

A date with a name, e.g. a birthday, an anniversary, a holiday, or a deadline.

## Programmatic Information

- Id
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the named date.
    validation:
        - call the validation on the ID
- Name
    type: string
    desc: The name of the date (e.g. `Date of Birth`).
    validation:
        - length >= 1 and <= 100
- Abbreviation
    type: string
    optional: true
    desc: A short form of the name (e.g. `DOB`).
    validation:
        - length >= 2 and <= 10
- Date
    type: [Date](date.md)
    desc: The date.
    validation:
        - call the validation on the Date

## Validation

- All required fields (see above) must be present.
- `Name` length must be >= 1 and <= 100.
- `Abbreviation`, if present, length must be >= 2 and <= 10.
- `Date` must be a valid, non-zero [Date](date.md).

## Notes

- Names are not unique: two named dates can share a name (e.g. a yearly event recorded once per year), and are told apart by `Id`.
- A Named Date is a single date. A date that repeats every year, such as a birthday, is recorded with the date it first happened.
