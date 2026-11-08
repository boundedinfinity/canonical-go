package affix

// Source of truth: domain-model/person/affix/affix-formatter.md

import (
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

const (
	prefixKind = "prefix"
	suffixKind = "suffix"
	abbrFlag   = "abbr"
)

var (
	formatterNameValidation        = validation.String[string]("name").Min(1).Max(30)
	formatterDescriptionValidation = validation.String[string]("description").Min(2).Max(500)
	formatterSeparatorValidation   = validation.String[string]("separator").Min(1).Max(10)
	formatterIdsValidation         = validation.Slice[id.ID]("categories").Min(1)

	// patternRegex matches a whole pattern. Group 1 is the kind with the
	// optional ".abbr"; group 2 is the optional category list.
	patternRegex = regexp.MustCompile(`^\{((?:prefix|suffix)(?:\.abbr)?)(?::([^}]+))?\}$`)

	// ErrInvalidFormatter is wrapped by every PrefixFormatter and
	// SuffixFormatter validation error. The field sentinels ErrId, ErrName,
	// and ErrDescription are shared with Affix.
	ErrInvalidFormatter = errorer.New("invalid affix formatter")
	ErrCategories       = errorer.New("categories")
	ErrSeparator        = errorer.New("separator")

	// ErrInvalidPattern is wrapped by every pattern parsing error.
	ErrInvalidPattern  = errorer.New("invalid affix pattern")
	ErrPatternKind     = errorer.New("pattern kind")
	ErrPatternCategory = errorer.New("pattern category")

	errFormatterIdFn          = errorer.Func(ErrInvalidFormatter, id.ErrInvalid)
	errFormatterNameFn        = errorer.Func(ErrInvalidFormatter, ErrName)
	errFormatterDescriptionFn = errorer.Func(ErrInvalidFormatter, ErrDescription)
	errFormatterCategoriesFn  = errorer.Func(ErrInvalidFormatter, ErrCategories)
	errFormatterSeparatorFn   = errorer.Func(ErrInvalidFormatter, ErrSeparator)

	errPatternFn         = errorer.Func(ErrInvalidPattern)
	errPatternKindFn     = errorer.Func(ErrInvalidPattern, ErrPatternKind)
	errPatternCategoryFn = errorer.Func(ErrInvalidPattern, ErrPatternCategory)
)

// AffixFormatter holds the fields shared by PrefixFormatter and
// SuffixFormatter.
//
// The spec's Categories field is declared on PrefixFormatter (as
// PrefixCategory values) and SuffixFormatter (as SuffixCategory values) so
// the compiler enforces which categories each one uses. AffixFormatter has
// no JSON methods of its own: they would be promoted and drop Categories.
type AffixFormatter struct {
	Id          id.ID                   `json:"id"`
	Name        string                  `json:"name"`
	Description optioner.Option[string] `json:"description,omitzero"`
	Abbreviate  bool                    `json:"abbreviate"`
	Separator   string                  `json:"separator"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidFormatter and the field's sentinel.
// Lengths are counted in characters (runes), not bytes.
func (this AffixFormatter) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errFormatterIdFn("%w", err))
	}

	if err := formatterNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errFormatterNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := formatterDescriptionValidation.Validate(this.Description.Get()); err != nil {
			errs = append(errs, errFormatterDescriptionFn("%w", err))
		}
	}

	if err := formatterSeparatorValidation.Validate(this.Separator); err != nil {
		errs = append(errs, errFormatterSeparatorFn("%w", err))
	}

	return errorer.Join(errs...)
}

// format implements the spec's Format operation. categories holds the IDs to
// keep; None keeps every affix. affix returns an element's Affix and its
// category ID.
func format[A any](this AffixFormatter, categories optioner.Option[[]id.ID], affixes []A, affix func(A) (Affix, id.ID)) string {
	var parts []string

	for _, a := range affixes {
		base, categoryId := affix(a)

		if categories.Defined() && !containsId(categories.Get(), categoryId) {
			continue
		}

		parts = append(parts, base.display(this.Abbreviate))
	}

	return strings.Join(parts, this.Separator)
}

func containsId(ids []id.ID, target id.ID) bool {
	for _, i := range ids {
		if i == target {
			return true
		}
	}

	return false
}

// parsePattern implements the spec's Parse Pattern operation for one kind.
// category returns the Category embedded in an element of categories.
func parsePattern[C any](kind, pattern string, categories []C, category func(C) Category) (bool, optioner.Option[[]C], error) {
	match := patternRegex.FindStringSubmatch(pattern)

	if match == nil {
		return false, optioner.None[[]C](), errPatternFn("%q does not match %s", pattern, patternRegex)
	}

	head := strings.Split(match[1], ".")

	if head[0] != kind {
		return false, optioner.None[[]C](), errPatternKindFn("%q is a %s pattern, expected %s", pattern, head[0], kind)
	}

	abbreviate := len(head) == 2 && head[1] == abbrFlag

	if match[2] == "" {
		return abbreviate, optioner.None[[]C](), nil
	}

	var errs []error
	var selected []C
	seen := map[id.ID]bool{}

	for _, name := range strings.Split(match[2], ",") {
		name = strings.TrimSpace(name)

		if name == "" {
			errs = append(errs, errPatternCategoryFn("%q has an empty category name", pattern))
			continue
		}

		var found []C

		for _, c := range categories {
			if category(c).Matches(name) {
				found = append(found, c)
			}
		}

		switch len(found) {
		case 0:
			errs = append(errs, errPatternCategoryFn("%q: unknown category %q", pattern, name))
			continue
		case 1:
		default:
			errs = append(errs, errPatternCategoryFn("%q: category %q matches %d categories", pattern, name, len(found)))
			continue
		}

		categoryId := category(found[0]).Id

		if seen[categoryId] {
			errs = append(errs, errPatternCategoryFn("%q: category %q is named more than once", pattern, name))
			continue
		}

		seen[categoryId] = true
		selected = append(selected, found[0])
	}

	if err := errorer.Join(errs...); err != nil {
		return false, optioner.None[[]C](), err
	}

	return abbreviate, optioner.Some(selected), nil
}

// formatPattern implements the spec's Pattern operation for one kind.
func formatPattern(kind string, abbreviate bool, names optioner.Option[[]string]) string {
	var sb strings.Builder

	sb.WriteString("{")
	sb.WriteString(kind)

	if abbreviate {
		sb.WriteString(".")
		sb.WriteString(abbrFlag)
	}

	if names.Defined() {
		sb.WriteString(":")
		sb.WriteString(strings.Join(names.Get(), ","))
	}

	sb.WriteString("}")
	return sb.String()
}
