# Data Transfer Objects (DTO)

Every [canonical-entity](canonical-entity.md) has a matching Data Transfer Object
(DTO). A DTO has the same fields as its model, except that every reference to
another canonical-entity holds that entity's `id` value instead of embedding it.

A DTO lets a model be stored or sent without copying the models it refers to.
Each referenced model is stored once in its own table (see
[SQL generation](sql.md)) and referred to everywhere else by `id`.

The DTO is derived from the model's spec. Individual specs do not describe it.

## Rules

- **References become IDs.** A field whose type is a canonical-entity becomes
  that entity's `id` value: an [ID](/docs/id/id.md), or the
  [Natural Key](natural-key.md)'s value if it has one (e.g. a Country reference
  would hold `"US"`). The cardinality is kept: a single reference becomes a
  single ID, and a `List` of references becomes a `List` of IDs.
- **At any depth.** References inside canonical-structs, and inside lists of
  structs, become IDs too. A canonical-struct that holds a reference, directly
  or in a nested struct, has a **DTO form** of its own, and its owner's DTO uses
  that form. For example, a [Length](/docs/measurement/length/length.md) holds
  a `Unit` that refers to a Length Unit (a canonical-entity), so a Length inside
  a DTO is a Length DTO, with `unit` holding the unit's ID.
- **Other fields are unchanged.** canonical-primitives, plain values (`string`,
  `integer`, `float`, `bool`), lists of them, and canonical-structs that hold no
  references at any depth (e.g. a
  [Date Range](/docs/measurement/time/date-range.md)) are copied exactly as the
  model declares them.
- **Optionality is unchanged.** An optional reference is an optional ID (or an
  optional list of IDs).
- **Field names are unchanged.** A reference field keeps the model's field name
  and [JSON](json.md) key: `prefixes` holds a list of IDs in the DTO, rather
  than a list of objects.
- **Validation matches the model.** Every field rule from the model's spec
  applies to the DTO. Each reference must be a valid `id` value of the
  referenced entity, and a referenced list must contain at least 1 element if
  present. Cross-field rules from the spec's `## Validation` section also apply.
- **Models with no references still get a DTO.** Their DTO has the same fields
  as the model, so callers can always use the DTO form of any canonical-entity.
  A canonical-struct with no references needs no DTO form, since it is copied as-is.

## Example

A [Name](/docs/person/name/name.md) holds a list of
[Prefix](/docs/person/affix/prefix.md) entities, and each Prefix refers to a
Prefix Category:

```json
{
  "id": "b12e7628-35b0-4ae5-b2d9-0f34f4828229",
  "prefixes": [
    {
      "id": "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c",
      "name": "Doctor",
      "abbreviations": ["Dr."],
      "category": { "id": "9a7e4c2b-1d3f-4b5a-8e6c-2f0d9b8a7c6e", "name": "Professional" }
    }
  ],
  "given-name": "Ada",
  "family-name": "Lovelace"
}
```

The Name DTO holds their IDs instead:

```json
{
  "id": "b12e7628-35b0-4ae5-b2d9-0f34f4828229",
  "prefixes": ["0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"],
  "given-name": "Ada",
  "family-name": "Lovelace"
}
```

The Prefix DTO likewise holds `"category": "9a7e4c2b-…"` instead of the
category object.

A reference inside a struct works the same way. A Person's Body Measurement
holds a `height` (a Length). In the Person DTO, it is a Length DTO:

```json
{ "height": { "amount": 1.75, "unit": "4c1d2e8f-6a3b-4f9e-8d7c-1b2a3c4d5e6f" } }
```

## Conversion

- **Model → DTO** replaces each referenced model, at any depth, with its `id`.
  It cannot fail.
- **DTO → Model** looks up each referenced `id` with a resolver supplied by the
  caller (for example, a database query), then validates the rebuilt model. It
  fails if any reference cannot be resolved or the rebuilt model is invalid, and
  reports every failure together.

## Go implementation

- The DTO for model `Xxx` is `XxxDto`, declared in the model's package in a
  `<model>-dto.go` file next to the model (e.g. `name.NameDto` in
  `lang/go/canonical/person/name/name-dto.go`, `affix.PrefixDto` in
  `lang/go/canonical/person/affix/prefix-dto.go`). Its test is `<model>-dto_test.go`.
- A canonical-struct with references gets its DTO form the same way
  (e.g. `length.LengthDto` in `lang/go/canonical/measurement/length/length-dto.go`).
- A reference field has type `id.ID`, `[]id.ID`, `optioner.Option[id.ID]`, or
  `optioner.Option[[]id.ID]` (or the natural key's type in place of `id.ID`).
- `XxxDto` has `Validate()` and validating `MarshalJSON` / `UnmarshalJSON`, the
  same as the model. It reports failures with the model's sentinels
  (`ErrInvalid`, `ErrPrefixes`, etc.). One exception: a cross-field rule that
  compares a reference's *content* to another field cannot be checked while the
  reference is still an `id.ID`. `ToModel` checks it after resolving, and
  `Validate` says so in a comment naming the rule (e.g.
  `SecureShellKeyPairDto`, whose algorithm code must equal its public key's key
  type).
- `Xxx.ToDto() XxxDto` converts a model to its DTO.
- `XxxDto.ToModel(...) (Xxx, error)` converts back. It takes one
  `resolve.Resolver[K, T]` per referenced model type, in field order, from the
  shared `lang/go/resolve` package (see [ADR 0007](/docs/adr/0007-shared-resolver-package.md)),
  where `K` is the reference's key type: `id.ID`, or the
  [Natural Key](natural-key.md)'s type. A struct DTO form's references count
  toward its owner's resolvers. A DTO with no references has `ToModel()` with
  no arguments.
- `resolve` also supplies the `Func[K, T]` adapter the tests build resolvers
  with, and the helpers `One`, `All`, `Option` and `OptionAll`. A repository
  implements `Resolver` for the entity it serves and asserts it next to its type:
  `var _ resolve.Resolver[id.ID, passport.Passport] = (*passportRepository)(nil)`.
- Resolution failures wrap `resolve.ErrResolve` and the resolver's error; a nil
  resolver wraps `resolve.ErrNoResolver`.
