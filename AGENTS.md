# AGENTS.md

This file provides guidance to AI coding agents working with code in this repository.

## What this is

`github.com/boundedinfinity/canonical-go` is a library of "canonical" domain models for real-world concepts such as people, phone numbers, currency, bookkeeping, vehicles, measurements, and ISO/ANSI specifications. There is no application or main binary.

The model definitions live in a separate repo, `canonical-entities`, checked out next to this one. Its `../canonical-entities/docs/` directory is the source of truth for every model, and language implementations are built from it under `lang/<language>/`.

This repo's `docs/` directory holds only the notes that apply to every model: `docs/domain-model.md` and `docs/global-notes/`. Don't add model specs to it.

## canonical-entities → lang/go

Every spec at `../canonical-entities/docs/<path>/<name>.md` maps to a Go file at `lang/go/<path>/<name>.go`. The test goes next to it at `lang/go/<path>/<name>_test.go`. For example, `../canonical-entities/docs/id/id.md` maps to `lang/go/id/id.go`. Links in the specs that start with `/docs/` are rooted at the `canonical-entities` repo.

- **Package:** the package name is the last directory segment. Hyphenated directories need a valid Go package name, so `mailing-address` becomes `package mailingaddress`. The import path is `github.com/boundedinfinity/canonical-go/lang/go/<path>`, and these packages live in the root `go.mod` module.
- **Template:** `lang/go/id` is the reference implementation, so copy its shape for new types.
  - A package doc comment names the source spec (`// Source of truth: canonical-entities/docs/...`).
  - Each type gets a constructor, `Parse` / `MustParse`, `String`, and `IsZero`, plus explicit `MarshalJSON` / `UnmarshalJSON` (encode as the spec's declared type, validate on decode, treat JSON `null` as a no-op) and `MarshalText` / `UnmarshalText` for map keys and other text encoders.
  - It also implements `driver.Valuer` (returns the string form) and `sql.Scanner` (accepts a string or `[]byte` and validates it like `Parse`), so it works as a query parameter and a scan target. See `docs/global-notes/sql.md`.
  - Validation rules from the spec's **Validation** lists are enforced in `Parse` / `UnmarshalText`. Failures return an error that wraps a package-level `ErrInvalid` sentinel.
  - Tests are table-driven, live in `<pkg>_test`, and cover the valid cases, every validation rule, and a JSON round-trip.
- **Global notes:** `docs/domain-model.md` and the notes in `docs/global-notes/` apply to every model. Read the relevant note before implementing one:
  - `json.md`: JSON serialization — kebab-case field names, `omitzero` on optional fields.
  - `sql.md`: SQL generation for SQLite, PostgreSQL, and MySQL/MariaDB: a `rowid` internal key plus a unique `id` column for every entity, a child table `<owner>__<field>` for each struct field, list, and list of references, and the type mapping for each dialect.
  - `dto.md`: data transfer objects: the DTO every canonical-entity gets, with references at any depth held as IDs.
  - `validation.md`: validation: all of a model's rules live in its `Validate` method.
- **Struct models:** `lang/go/label` (scalar fields) and `lang/go/person/name` (list fields) are the reference implementations for structs that hold several fields.
  - File order: `var` block (validators, errors), type, methods (`Validate`, JSON), then constructors (`New`, `MustNew`) at the bottom.
  - Spec fields map to exported Go fields with kebab-case JSON tags. A field whose spec type links to another spec uses that package's type, so `[Id](...)` becomes `id.ID`.
  - Optional fields use `optioner.Option[T]` with the `omitzero` JSON tag, never `omitempty`: `omitempty` does not omit structs, so a `None` option would be written as `null`. Optional lists (`Type: List string`) are `optioner.Option[[]string]`, built with `optioner.OfSlice`, which turns an empty slice into `None`. A JSON `[]` decodes as present-but-empty and fails the "at least 1 element" rule.
  - Field rules are declared once as package-level validators built with `lang/go/validation`, e.g. `validation.String[string]("name").Min(1).Max(20)` or `validation.Slice[string]("first").Min(1).Each(elemValidator)`. String lengths count runes.
  - `Validate()` checks every field (optional ones only when present) and returns all failures together via `errorer.Join`. Each failure wraps `ErrInvalid` plus a per-field sentinel such as `ErrName`. `ErrId` aliases `id.ErrInvalid`. It calls `Validate()` on any nested types, and cross-field rules from the spec's `# Validation` section get their own sentinel (e.g. `name.ErrRequired`). Keep every check inline in `Validate()`, including per-element loops over lists. Don't split validation into helper functions (no `validateEach` / `validateParts`) unless the spec's `## Notes` says to, or you've proposed a good reason and the user agreed. Package-level validators and calls to nested `Validate()` are fine.
  - `New(...)` creates a new `id.New()` and validates the result. `MustNew` panics instead of returning an error.
  - `MarshalJSON` / `UnmarshalJSON` go through an alias type. `UnmarshalJSON` calls `Validate()` and leaves the receiver untouched on error or JSON `null`.
- **DTOs:** every canonical-entity `Xxx` also gets an `XxxDto` in `<model>-dto.go` (test: `<model>-dto_test.go`), following `docs/global-notes/dto.md`. `lang/go/person/name/name-dto.go` (lists of references) and `lang/go/person/affix/prefix-dto.go` (a single reference) are the references; `lang/go/label/label-dto.go` shows a model with no references.
  - A field holding another canonical-entity holds its `id` value (`id.ID`, or the natural key's type) instead, keeping the cardinality and optionality (`id.ID`, `[]id.ID`, `optioner.Option[[]id.ID]`, ...) and the same JSON key. This applies at any depth: a canonical-struct that holds a reference gets its own DTO form (`LengthDto`), used inside its owner's DTO. canonical-primitives and canonical-structs with no references are copied as-is.
  - The DTO has `Validate()` (same rules and sentinels as the model, with each reference checked as an ID) and validating JSON. Write its checks out in full, even where they repeat the model's (see `name-dto.go`). The exception is a DTO with no references, which can convert to the model and reuse its `Validate` (see `label-dto.go`).
  - `Xxx.ToDto()` converts to the DTO. `XxxDto.ToModel(...)` takes one `resolver.Resolver[K, T]` (`lang/go/resolver`) per referenced type in field order (`K` is `id.ID`, or the natural key's type), resolves with `resolver.One` / `All` / `Option` / `OptionAll` (failures wrap `resolver.ErrResolve`), reports every failure, then validates the rebuilt model. Tests can build resolvers with `resolver.Func`.
- **SQL:** every entity also gets a generated `<model>-sql.go` (test: `<model>-sql_test.go`), following `docs/global-notes/sql.md`. It holds the DDL for each dialect and the operations `CreateTables`, `Insert`, `Update`, `Upsert`, `Get`, and `Delete`. These work on the entity's DTO, turning reference IDs into `rowid`s by subquery, and for a data set it adds a load function that upserts the embedded JSON. It is our own generator on plain `database/sql`, not an ORM (`docs/adr/0001-own-sql-generator.md`).
  - `lang/go/database` holds the shared `Dialect` type (placeholders, quoting, internal key syntax, enum DDL, upsert syntax, name-length limits) and transaction helpers. `lang/go/database/load` holds load-all, which runs every data set's load function in dependency order.
  - Tests always run on SQLite through `modernc.org/sqlite`. PostgreSQL (`pgx`) and MySQL (`go-sql-driver/mysql`) tests run only when `CANONICAL_POSTGRES_DSN` / `CANONICAL_MYSQL_DSN` are set.
- **Natural keys and data sets:** `lang/go/specification/iso/iso-3166` is the reference for a **Natural Key** model (see `docs/global-notes/natural-key.md`: the key is the `id` field, typed by the spec's `## Identity` value; this package predates that and still names it `Alpha2` until it's regenerated) and for a spec with a data file. The package keeps a copy of the spec's JSON, refreshed by `go generate ./lang/go/specification/...` (a `//go:generate cp` line), and embeds it with `go:embed`. A test fails if the copy drifts from `../canonical-entities/docs/`. The data loads into package-level lists (`CountryCodes`, `Subdivisions`) that provide the spec's `## Lookup` operations and implement `resolver.Resolver` by natural key. Format rules use `validation.String(...).Match(regexp)` and `.URL("http", "https")`.
- **Dependencies:** use the standard library plus go-commoner's `errorer` (errors, via `errorer.Func(ErrInvalid, ...)`), `optioner` (optional fields), and `idiomatic/stringer` (string helpers such as `RemoveDiacritics`; check that a helper matches the spec, e.g. `ToTitle` upper-cases every letter and `TruncateEnd` counts bytes), and the in-repo `lang/go/validation` package for field rules. Tests also use `testify`, and the SQL tests use `modernc.org/sqlite`, `pgx`, and `go-sql-driver/mysql`. Don't import this repo's legacy `z_idiomatic/` packages. Go 1.27 includes a standard `uuid` package, which `lang/go/id` uses.
- **Spec format:** a spec has `## Shape`, `## Identity`, and `## Fields` sections, with one `###` heading per field listing its **Type**, **Required**, **Description**, and **Validation**. `## Validation` holds cross-field rules, and `## Notes` holds references and implementation hints, such as which library to use.
- **Change order:** specs change in `canonical-entities`, and this repo follows by regenerating its language code. Never edit anything in the `canonical-entities` repo from here: read it only. Don't add behavior to `lang/go` that the spec doesn't describe. If the spec is ambiguous or out of date, ask.

## Commands

- `go test ./lang/...`: test all of the new spec-driven code. This should always pass.
- `go test ./lang/go/id -run Test_Parse`: run a single test
- `go vet ./lang/...`, `gofmt -l lang`
- `just test`: `go test ./...` across the whole repo, including legacy code that is known to fail
- `just commit` / `just push` / `just publish m=<tag>`: git add-all, commit, push, and tag helpers

## Legacy code (`z_idiomatic/`)

`z_idiomatic/<domain>/` holds the older hand-written models. It is being removed piece by piece as the specs in `canonical-entities` replace it, so it can disappear at any time.

- Use it as reference material when writing a spec or a `lang/go` package, but don't extend it, and don't make anything depend on it.
- Specs must stand on their own. Don't link to or mention `z_idiomatic/` paths in the specs: move whatever a spec needs (data, rules, references, the reason for a design choice) into the spec itself.
- It depends on `go-commoner`, through `replace github.com/boundedinfinity/go-commoner => ../go-commoner` in `go.mod`, so that sibling repo must be checked out. `lang/go` shares this requirement.
- It doesn't fully build or pass tests: `specification/iso/iso3166/internal` has no `main`, and tests fail in `measurement/length`, `phone`, `check_algo`, and `sql`. Don't assume a red `go test ./...` was caused by your change.
- Its conventions differ from `lang/go`. It uses `ider.Id` instead of `id.ID`, and static data embedded in `*.data.go` / `*.data.json` files that are loaded in `init()`.

## Style

- Methods use `this` as the receiver name. Staticcheck (`staticcheck.conf`) disables ST1003 and ST1006 to allow it.
- `.editorconfig` sets 4-space indentation and LF line endings. `gofmt` still uses tabs for `.go` files.
