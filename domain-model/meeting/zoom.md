# Zoom Meeting

## Programmatic Information

- ID
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the country.
    validation:
        - call the validation on the ID
- Meeting ID:
    type: integer
    desc: The Zoom meeting ID.  Example: ID: 92327174776
- Organizers:
    type: List of [People](/domain-model/person/person.md)
- Attendees:
    type: List of [People](/domain-model/person/person.md)

