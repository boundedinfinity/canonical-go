# Affix Formatter

The "base" struct for formatting a list of [Affixes](affix.md) (prefixes or
suffixes) into a single string, such as `Dr. Mr.` or `Jr. PhD`.

## Programmatic Information

- Id
    type: [Id](/domain-model/id/id.md)
    desc: The unique identifier of the formatter.
    validation:
        - call the validation on the ID
- Name
    type: string
    desc: The name of the formatter, such as `Common abbreviated prefixes`.
    validation:
        - length >= 1 and <= 30
- Description
    type: string
    desc: The description of the formatter.
    optional: true
    validation:
        - length >= 2 and <= 500
- Abbreviate
    type: boolean
    desc: >
        If true, each affix is written as its primary (first) abbreviation.
        An affix with no abbreviations is written as its name.
        If false, each affix is written as its name.
- Categories
    type: List of [Prefix Category](prefix-category.md) for a [Prefix Formatter](prefix-formatter.md), or List of [Suffix Category](suffix-category.md) for a [Suffix Formatter](suffix-formatter.md)
    desc: >
        Only affixes in one of these categories are written. If absent, every
        affix is written.
    optional: true
    validation:
        - if present, at least 1 element
        - call the validation on each category
- Separator
    type: string
    desc: The string written between affixes, such as a single space.
    validation:
        - length >= 1 and <= 10

## Validation

- All required fields (see above) must be present.
- `ID` must be a valid [Id](/domain-model/id/id.md).
- `Name` length must be >= 1 and <= 30.
- `Description`, if present, length must be >= 2 and <= 500.
- `Categories`, if present, must contain at least 1 element, and each category must be valid.
- A [Prefix Formatter](prefix-formatter.md) must use [Prefix Categories](prefix-category.md), and a [Suffix Formatter](suffix-formatter.md) must use [Suffix Categories](suffix-category.md).
- `Separator` length must be >= 1 and <= 10.

## Operations

- Format
    input: List of [Prefix](prefix.md) for a [Prefix Formatter](prefix-formatter.md), or List of [Suffix](suffix.md) for a [Suffix Formatter](suffix-formatter.md)
    output: string
    desc: >
        1. If `Categories` is present, keep only the affixes whose category
           `Id` matches one of the `Categories`. Otherwise keep every affix.
        2. Write each kept affix, in input order, as its primary abbreviation
           (if `Abbreviate` is true and it has one) or its name.
        3. Join the results with `Separator`.

        An empty input, or one where no affix is kept, gives an empty string.
- Parse Pattern
    input: >
        A pattern string (see [Pattern](#pattern)) and the list
        of categories to look names up in (the [Prefix Category](prefix-category.md)
        data for a [Prefix Formatter](prefix-formatter.md), or the
        [Suffix Category](suffix-category.md) data for a [Suffix Formatter](suffix-formatter.md))
    output: the formatter's `Abbreviate` and `Categories`, or an error
    desc: >
        Parses a pattern into formatter settings, following the
        [Pattern](#pattern) rules. Each category name is looked up with the
        category's `Matches` operation (see [Category](category.md)).
- Pattern
    output: string
    desc: >
        Writes the formatter's settings as a pattern string, the inverse of
        `Parse Pattern`: the kind, `.abbr` if `Abbreviate` is true, then
        `:` and the category names joined with `,` if `Categories` is
        present. For example, a prefix formatter with `Abbreviate` true and
        the `Common` category gives `{prefix.abbr:Common}`.

## Pattern

A pattern is a compact text form of a formatter's settings, such as
`{prefix.abbr:common}` or `{suffix:generational,academic degree}`.

```text
{<kind>[.abbr][:<category>[,<category>...]]}
```

| Part | Required | Meaning |
| - | - | - |
| `<kind>` | yes | `prefix` or `suffix`. Must match the formatter type: `prefix` for a [Prefix Formatter](prefix-formatter.md), `suffix` for a [Suffix Formatter](suffix-formatter.md). |
| `.abbr` | no | Sets `Abbreviate` to true. Without it, `Abbreviate` is false. |
| `:<category>,...` | no | Sets `Categories`. Without it, `Categories` is absent and every affix is written. |

A pattern must match this regular expression (RE2 / Go `regexp` syntax), which
matches the whole string:

```regex
^\{((?:prefix|suffix)(?:\.abbr)?)(?::([^}]+))?\}$
```

- Group 1 is the kind, with the optional `.abbr`. Split it on `.`: the first
  part is the kind, and a second part (`abbr`) sets `Abbreviate`.
- Group 2, if present, is the category list. Split it on `,`, trim spaces from
  each name, and compare names ignoring case.

### Pattern validation

- The pattern must match the regular expression above.
- The kind must match the formatter type.
- If a category list is present, each name must be non-empty after trimming.
- Each category name must match exactly one category in the given list (by
  `Name`, ignoring case). An unknown name is an error.
- The same category must not be named twice.

## Notes

- Ported from the legacy `z_idiomatic/person/affix/formatter.go`, which stored
  only the pattern string and parsed it on every `Format` call. This spec
  stores the parsed settings (`Abbreviate`, `Categories`) and keeps the pattern
  as a text form for input and display. The kind is now the formatter type,
  and categories are referenced as entities, looked up by name only when a
  pattern is parsed.
- The legacy regular expression was
  `{((?:prefix|suffix)(?:\.abbr)?)(?::(.*))?}`. The one above differs in that:
    - it is anchored with `^` and `$`, so text around the pattern is rejected;
    - `{` and `}` are escaped;
    - the category list is `[^}]+` instead of `.*`, so `{prefix:}` (an empty
      list) is rejected and the list cannot run past the closing `}`.
- The legacy defaults were `PrefixFormatter()` with pattern
  `{prefix.abbr:common}` and `SuffixFormatter()` with pattern
  `{suffix.abbr:common}`, both with a single-space separator. There is no
  `common` [Suffix Category](suffix-category.md) in the data, so the suffix
  default has no direct equivalent.
- Legacy bugs not carried over:
    - It used `FindAllString`, which returns whole matches rather than capture
      groups, so the kind, `.abbr` and categories were never actually read.
    - It computed the category filter and then discarded it, so it always
      wrote every affix. `Format` above applies the filter.
    - Unknown category names were silently ignored. `Parse Pattern` reports
      them as errors.
