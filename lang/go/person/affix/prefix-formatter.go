package affix

// Source of truth: domain-model/person/affix/prefix-formatter.md,
// domain-model/person/affix/affix-formatter.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	prefixCategoriesValidation = validation.Slice[PrefixCategory]("categories").Min(1)
)

// PrefixFormatter formats a list of Prefix values into a single string, such
// as "Dr. Mr.". It embeds the AffixFormatter fields and adds an optional list
// of PrefixCategory values to filter by. JSON is flat: {"id", "name",
// "description", "abbreviate", "separator", "categories"}.
type PrefixFormatter struct {
	AffixFormatter
	Categories optioner.Option[[]PrefixCategory] `json:"categories,omitzero"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidFormatter and the field's sentinel (ErrName,
// etc.). A category failure wraps ErrCategories and the category's own errors.
func (this PrefixFormatter) Validate() error {
	errs := []error{this.AffixFormatter.Validate()}

	if this.Categories.Defined() {
		if err := prefixCategoriesValidation.Validate(this.Categories.Get()); err != nil {
			errs = append(errs, errFormatterCategoriesFn("%w", err))
		}

		for i, category := range this.Categories.Get() {
			if err := category.Validate(); err != nil {
				errs = append(errs, errFormatterCategoriesFn("[%d] %w", i, err))
			}
		}
	}

	return errorer.Join(errs...)
}

// Format writes prefixes as a single string. If Categories is present, only
// prefixes in one of those categories (matched by Id) are written. Each is
// written as its primary abbreviation (if Abbreviate is true and it has one)
// or its name, in input order, joined with Separator.
func (this PrefixFormatter) Format(prefixes []Prefix) string {
	return format(this.AffixFormatter, optioner.Map(this.Categories, prefixCategoryIds), prefixes, func(p Prefix) (Affix, id.ID) {
		return p.Affix, p.Category.Id
	})
}

// Pattern returns the formatter's settings as a pattern string, such as
// "{prefix.abbr:Common}". It is the inverse of ParsePrefixPattern.
func (this PrefixFormatter) Pattern() string {
	return formatPattern(prefixKind, this.Abbreviate, optioner.Map(this.Categories, prefixCategoryNames))
}

// MarshalJSON implements json.Marshaler.
func (this PrefixFormatter) MarshalJSON() ([]byte, error) {
	type alias PrefixFormatter
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PrefixFormatter. A JSON null leaves the PrefixFormatter unchanged.
func (this *PrefixFormatter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrefixFormatter
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	formatter := PrefixFormatter(decoded)

	if err := formatter.Validate(); err != nil {
		return err
	}

	*this = formatter
	return nil
}

func prefixCategoryIds(categories []PrefixCategory) []id.ID {
	ids := make([]id.ID, len(categories))

	for i, category := range categories {
		ids[i] = category.Id
	}

	return ids
}

func prefixCategoryNames(categories []PrefixCategory) []string {
	names := make([]string, len(categories))

	for i, category := range categories {
		names[i] = category.Name
	}

	return names
}

// ParsePrefixPattern parses a prefix pattern, such as "{prefix.abbr:common}",
// into a PrefixFormatter's Abbreviate and Categories. Category names are
// looked up in categories with Category.Matches. Failures wrap
// ErrInvalidPattern, plus ErrPatternKind for a "suffix" pattern or
// ErrPatternCategory for an empty, unknown, ambiguous, or repeated name.
func ParsePrefixPattern(pattern string, categories []PrefixCategory) (bool, optioner.Option[[]PrefixCategory], error) {
	return parsePattern(prefixKind, pattern, categories, func(c PrefixCategory) Category {
		return c.Category
	})
}

// NewPrefixFormatter returns a validated PrefixFormatter with a new ID.
// An empty description is treated as not present, and an empty categories
// slice as no category filter.
func NewPrefixFormatter(name, description string, abbreviate bool, categories []PrefixCategory, separator string) (PrefixFormatter, error) {
	formatter := PrefixFormatter{
		Id:          id.New(),
		Name:        name,
		Description: optioner.OfZero(description),
		Abbreviate:  abbreviate,
		Categories:  optioner.OfSlice(categories),
		Separator:   separator,
	}

	if err := formatter.Validate(); err != nil {
		return PrefixFormatter{}, err
	}

	return formatter, nil
}

// MustNewPrefixFormatter is like NewPrefixFormatter but panics if the
// PrefixFormatter is invalid.
func MustNewPrefixFormatter(name, description string, abbreviate bool, categories []PrefixCategory, separator string) PrefixFormatter {
	formatter, err := NewPrefixFormatter(name, description, abbreviate, categories, separator)

	if err != nil {
		panic(err)
	}

	return formatter
}
