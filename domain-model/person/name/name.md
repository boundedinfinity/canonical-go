# Name

**Entity**

The name of a person (can be real, fictional or otherwise)

## Programmatic Information

- Id
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the label.
    validation:
        - call the validation on the ID
- Prefix
    description: The name's prefixes
    type: List [Prefix](/domain-model/person/affix/prefix.md)
    optional: true
    validation:
        - if present, at least 1 element
        - call the validation on each Prefix
- First
    description: The first names
    type: List strings
    optional: true
    validation:
        - if present, at least 1 element
        - each string length >= 1 and <= 30 
- Middle
    description: The middle names
    type: List strings
    optional: true
    validation:
        - if present, at least 1 element
        - each string length >= 1 and <= 30 
- Last
    description: The last names
    type: List strings
    optional: true
    validation:
        - if present, at least 1 element
        - each string length >= 1 and <= 30 
- Suffix
    description: The name's suffixes
    type: List [Suffix](/domain-model/person/affix/suffix.md)
    optional: true
    validation:
        - if present, at least 1 element
        - call the validation on each Suffix


# Validation

- At least one of `First`, `Middle`, or `Last` must be present — a `Personal Name` with none of them set is meaningless, even though each is individually optional.
- `First`, `Middle`, and `Last`, if present, must each contain at least one element, and each name string must have length >= 1 and <= 30.
