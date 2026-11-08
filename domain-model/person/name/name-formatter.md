# Name Formatter

**Entity**

Formats a [Name](name.md) into a single string using a pattern, such as
`{first} {middle} {last}` (`Given1 Middle1 Family1`) or
`{first[1]:normalize[10],lower}.{last[-1]:normalize[10],lower}@example.com`
(`given1.family1@example.com`).

## Programmatic Information

- Id
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the formatter.
    validation:
        - call the validation on the ID
- Name
    type: string
    desc: The name of the formatter, such as `Western`.
    validation:
        - length >= 1 and <= 30
- Description
    type: string
    desc: The description of the formatter.
    optional: true
    validation:
        - length >= 2 and <= 500
- Pattern
    type: string
    desc: The pattern used to format a name (see [Pattern](#pattern)).
    validation:
        - length >= 1 and <= 200
        - must follow the [Pattern](#pattern) rules

## Validation

- All required fields (see above) must be present.
- `ID` must be a valid [Id](/domain-model/id/id.md).
- `Name` length must be >= 1 and <= 30.
- `Description`, if present, length must be >= 2 and <= 500.
- `Pattern` length must be >= 1 and <= 200, and it must follow the [Pattern](#pattern) rules.

## Operations

- Format
    input: [Name](name.md)
    output: string, or an error if the `Pattern` does not follow the [Pattern](#pattern) rules
    desc: >
        1. Start from the `Pattern`.
        2. Remove every `all` placeholder.
        3. Replace every other placeholder with its part of the name, as
           described in [Placeholders](#placeholders).
        4. Collapse each run of whitespace into a single space, and trim
           whitespace from both ends.

        A part that is absent from the name (or selects no elements) is
        replaced with an empty string, so `{first} {middle} {last}` with no
        middle names gives `Given1 Family1`, not `Given1  Family1`.
        `Format` must not change the input name.
- Email
    input: an email domain (such as `example.com`) and a truncate length (>= 0)
    output: Name Formatter
    desc: >
        Returns a new formatter (new `Id`, `Name` `Email`) with the pattern
        `{first[1]:normalize[<n>],lower}.{last[-1]:normalize[<n>],lower}@<domain>`:
        the first first name and the last last name, each truncated to `<n>`
        characters (0 means no truncation), with diacritics removed and
        lower-cased, joined by `.`, then `@` and the domain.

## Pattern

A pattern is literal text with placeholders in braces. Text outside
placeholders is copied to the output as-is. Placeholders are found with this
regular expression (RE2 / Go `regexp` syntax):

```regex
\{([^{}]+)\}
```

Group 1 is the placeholder body.

### Placeholders

```text
{<part>[[<count>]][:<control>[,<control>...]]}
```

A placeholder body must match:

```regex
^(first|middle|last|all)(?:\[(-?[0-9]+)\])?(?::(.+))?$
```

| Part | Meaning |
| - | - |
| `first` | The name's `First` list. |
| `middle` | The name's `Middle` list. |
| `last` | The name's `Last` list. |
| `all` | Not replaced with anything. Its controls apply to every other placeholder in the pattern, before that placeholder's own controls. |

**Count** selects which elements of the part are used:

| Count | Elements |
| - | - |
| absent or `0` | all elements |
| `n` > 0 | the first `n` elements (all of them if there are fewer than `n`) |
| `n` < 0 | the last `-n` elements (all of them if there are fewer than `-n`) |

The selected elements have each control applied, in order, and are then joined
with a single space.

### Controls

Controls are separated by `,`. Each control must match:

```regex
^(lower|upper|title|truncate|normalize)(?:\[([0-9]+)\])?$
```

| Control | Argument | Effect on each element |
| - | - | - |
| `lower` | none | Lower-case. |
| `upper` | none | Upper-case. |
| `title` | none | Title-case: the first letter of each word upper-case, the rest lower-case. A word is a run of letters, so `mary-jane o'neil` becomes `Mary-Jane O'Neil`. |
| `truncate[n]` | required, `n` >= 1 | Keep the first `n` characters (runes). |
| `normalize[n]` | optional, `n` >= 0 | Keep the first `n` characters if `n` > 0, then remove diacritics (`é` becomes `e`). |

### Pattern validation

- Every placeholder body must match the placeholder regular expression.
- Every control must match the control regular expression.
- `lower`, `upper`, and `title` take no argument.
- `truncate` must have an argument >= 1.
- `all` takes no count.
- A pattern may have at most one `all` placeholder.

## Data

| Name **Data** | Pattern |
| - | - |
| Western | `{first} {middle} {last}` |
| Eastern | `{last} {first} {middle}` |

The list of name formatters is in [name-formatter.json](name-formatter.json),
as an array of name formatter DTOs (see [DTO](/domain-model/global-notes/dto.md))
in the order of the table above. The data loader takes the contents of this
file as input and returns a stream of name formatters, in data order:

```json
{
    "id": "<a fixed UUIDv4>",
    "name": "Western",
    "description": "First names, then middle names, then last names.",
    "pattern": "{first} {middle} {last}"
}
```

Across the data set, `Id` and `Name` are each unique.

## Examples

| Name | Formatter | Output |
| - | - | - |
| First `Given1`, Last `Family1` | Western | `Given1 Family1` |
| First `Given1`, Middle `Middle1`, Last `Family1` | Western | `Given1 Middle1 Family1` |
| First `Given1`, Last `Family1` | Eastern | `Family1 Given1` |
| First `Given1`, Middle `Middle1`, Last `Family1` | Eastern | `Family1 Given1 Middle1` |
| First `Given1`, Last `Family1` | Email(`example.com`, 10) | `given1.family1@example.com` |
| First `Given1`, Middle `Middle1`, Last `Family1`, `Family2` | Email(`example.com`, 10) | `given1.family2@example.com` |

## Notes

- Removing diacritics needs Unicode decomposition (NFD, then dropping
  combining marks), which the Go standard library does not provide. In Go,
  use go-commoner's `stringer.RemoveDiacritics`
  (`github.com/boundedinfinity/go-commoner/idiomatic/stringer`).
- Don't use go-commoner's `stringer.ToTitle` or `stringer.TruncateEnd` for
  `title` and `truncate`: `ToTitle` upper-cases every letter (it wraps
  `strings.ToTitle`), and `TruncateEnd` counts bytes, so it can split a
  multi-byte character.
- The placeholder regular expression excludes `{` and `}` from the body, so a
  stray brace cannot swallow the next placeholder.
- The name's `Prefix` and `Suffix` have no placeholder. Adding `{prefix}` /
  `{suffix}` placeholders that use a
  [Prefix Formatter](/domain-model/person/affix/prefix-formatter.md) /
  [Suffix Formatter](/domain-model/person/affix/suffix-formatter.md) is a
  possible extension.
