# Person

**Entity**

This is a person

## Programmatic Information

Properties:

- BirthLocation
- LocationRange
- ProfessionalCrednetials
- MarriageCertificate
- MarialStatus
    - Statee
    - Date Range
- Phone Numbers
    - Phone
    - Date Range
- Employment
    - Employer
    - Date Range
- Netowrk
    - Relatives
        - List
            - Person
            - Relation
    - Friends
    - Aquinces
    - Cowokers

Operations:

- LegalName
    - inputs:
    - outputs:
        - [Name](/domain-model/person/name/name.md) return the Names[0].Name value.
        - boolean: true if the person has a name, false when `Names` is not present (the Name is then the zero value).

## Validation

- All required fields (see above) must be present.

## Notes

- The first of the `Names` is the person's legal name.
