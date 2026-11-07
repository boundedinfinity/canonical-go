# Year

A year of the Gregorian calendar, with no month or day

## Programmatic Information

Follows [ISO 8601](https://www.iso.org/iso-8601-date-and-time-format.html) year numbering, which uses year 0 and negative years for years before 1 AD (astronomical year numbering).

- Year
    type: integer
    desc: The year number, e.g. 2026, 0 (1 BC), or -2999 (3000 BC).
    validation:
        - must be a whole number

Operations:
    - Number:
        inputs: (none)
        outputs:
            - integer
        desc: Returns the year number.
    - IsLeap:
        inputs: (none)
        outputs:
            - boolean
        desc: >
            Returns true if the year is a leap year in the proleptic Gregorian calendar: divisible by 4,
            except years divisible by 100 that are not divisible by 400. Year 0 is a leap year.

## Notes

- Year 0 is 1 BC, year -1 is 2 BC, and in general year -n is n + 1 BC. There is no year 0 in BC/AD numbering, so converting between the two shifts every BC year by one.
- Year 0 is a valid year, so there is no "must not be zero" rule. The zero value is year 0.
- Serialize as a JSON number (e.g. `-1200`). Its text form, used for example as a map key, is the decimal year with a leading `-` for negative years (e.g. `"-1200"`); parsing text accepts nothing else (`"+2026"`, `"1200 BC"`, `" 2026"`).
- A Year can be built from a native date or date-time; the year is taken in that value's own time offset.
- The language's string representation (e.g. Go's `String()`) is the decimal year, e.g. "2026".
- The data was based on the legacy implementation `z_idiomatic/measurement/time/year.go` (removed in commit `1cc382e`).
