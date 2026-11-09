# Mass

An amount of mass in a given unit, e.g. 12.5 kilograms or 3 pounds

## Programmatic Information

- Mass
    type: string
    desc: The amount and the unit's symbol, separated by one space, e.g. "12.5 kg" or "3 lb".
    validation:
        - must be an amount, one space, then a [Mass Unit](mass-unit.md)

Components:
    - Amount
        type: number
        validation:
            - must be >= 0
            - must be a finite number
    - Unit
        type: [Mass Unit](mass-unit.md)
        validation:
            - call the validation on the Mass Unit

Operations:
    - Convert:
        inputs:
            - [Mass Unit](mass-unit.md)
        outputs:
            - [Mass](mass.md)
        desc: >
            Returns the same mass in the given unit, converting through kilograms with each unit's
            factor, e.g. 1 lb converted to kg is 0.45359237 kg.
    - Compare:
        inputs:
            - [Mass](mass.md)
        outputs:
            - integer
        desc: >
            Returns -1, 0, or 1 as this mass is less than, equal to, or greater than the input, comparing both
            in kilograms, so masses in different units compare correctly.
    - GreaterThan:
        inputs:
            - [Mass](mass.md)
        outputs:
            - boolean
        desc: >
            Returns true if this mass is greater than the input, false otherwise. Same as `Compare`
            returning 1.
    - LessThan:
        inputs:
            - [Mass](mass.md)
        outputs:
            - boolean
        desc: >
            Returns true if this mass is less than the input, false otherwise. Same as `Compare`
            returning -1.

## Notes

- Serialize as the string form, with the amount in plain decimal (no exponent) and the shortest digits that round-trip (e.g. "12.5 kg", "0.000001 g").
- Parsing accepts an amount of digits with an optional decimal part ("12", "12.5", "0.5"), one space, then the unit as its symbol or name (see [Mass Unit](mass-unit.md)), e.g. "12.5 kg" or "3 pound". It does not accept a sign, an exponent, a missing space, or extra spaces ("-1 kg", "1e3 kg", "12kg", "12  kg").
- A mass of 0 is valid, but the unit must be set: an unset Mass fails validation.
- Amounts are floating-point numbers, so a conversion can differ from the exact value in the last digit, and `Compare`, `GreaterThan`, and `LessThan` can then report two masses that are equal on paper (e.g. 16 oz and 1 lb) as different. Round the amounts first when an exact match matters.
