package affix

// Source of truth: domain-model/person/affix/suffix-formatter.md,
// domain-model/person/affix/affix-formatter.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	suffixCategoriesValidation = validation.Slice[SuffixCategory]("categories").Min(1)
)

// SuffixFormatter formats a list of Suffix values into a single string, such
// as "Jr. PhD". It embeds the AffixFormatter fields and adds an optional list
// of SuffixCategory values to filter by. JSON is flat: {"id", "name",
// "description", "abbreviate", "separator", "categories"}.
type SuffixFormatter struct {
	AffixFormatter
	Categories optioner.Option[[]SuffixCategory] `json:"categories,omitzero"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidFormatter and the field's sentinel (ErrName,
// etc.). A category failure wraps ErrCategories and the category's own errors.
func (this SuffixFormatter) Validate() error {
	errs := []error{this.AffixFormatter.Validate()}

	if this.Categories.Defined() {
		if err := suffixCategoriesValidation.Validate(this.Categories.Get()); err != nil {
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

// Format writes suffixes as a single string. If Categories is present, only
// suffixes in one of those categories (matched by Id) are written. Each is
// written as its primary abbreviation (if Abbreviate is true and it has one)
// or its name, in input order, joined with Separator.
func (this SuffixFormatter) Format(suffixes []Suffix) string {
	return format(this.AffixFormatter, optioner.Map(this.Categories, suffixCategoryIds), suffixes, func(p Suffix) (Affix, id.ID) {
		return p.Affix, p.Category.Id
	})
}

// Pattern returns the formatter's settings as a pattern string, such as
// "{suffix.abbr:Generational}". It is the inverse of ParseSuffixPattern.
func (this SuffixFormatter) Pattern() string {
	return formatPattern(suffixKind, this.Abbreviate, optioner.Map(this.Categories, suffixCategoryNames))
}

// MarshalJSON implements json.Marshaler.
func (this SuffixFormatter) MarshalJSON() ([]byte, error) {
	type alias SuffixFormatter
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// SuffixFormatter. A JSON null leaves the SuffixFormatter unchanged.
func (this *SuffixFormatter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SuffixFormatter
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	formatter := SuffixFormatter(decoded)

	if err := formatter.Validate(); err != nil {
		return err
	}

	*this = formatter
	return nil
}

func suffixCategoryIds(categories []SuffixCategory) []id.ID {
	ids := make([]id.ID, len(categories))

	for i, category := range categories {
		ids[i] = category.Id
	}

	return ids
}

func suffixCategoryNames(categories []SuffixCategory) []string {
	names := make([]string, len(categories))

	for i, category := range categories {
		names[i] = category.Name
	}

	return names
}

// ParseSuffixPattern parses a suffix pattern, such as "{suffix.abbr:generational}",
// into a SuffixFormatter's Abbreviate and Categories. Category names are
// looked up in categories with Category.Matches. Failures wrap
// ErrInvalidPattern, plus ErrPatternKind for a "prefix" pattern or
// ErrPatternCategory for an empty, unknown, ambiguous, or repeated name.
func ParseSuffixPattern(pattern string, categories []SuffixCategory) (bool, optioner.Option[[]SuffixCategory], error) {
	return parsePattern(suffixKind, pattern, categories, func(c SuffixCategory) Category {
		return c.Category
	})
}

// NewSuffixFormatter returns a validated SuffixFormatter with a new ID.
// An empty description is treated as not present, and an empty categories
// slice as no category filter.
func NewSuffixFormatter(name, description string, abbreviate bool, categories []SuffixCategory, separator string) (SuffixFormatter, error) {
	formatter := SuffixFormatter{
		Id:          id.New(),
		Name:        name,
		Description: optioner.OfZero(description),
		Abbreviate:  abbreviate,
		Categories:  optioner.OfSlice(categories),
		Separator:   separator,
	}

	if err := formatter.Validate(); err != nil {
		return SuffixFormatter{}, err
	}

	return formatter, nil
}

// MustNewSuffixFormatter is like NewSuffixFormatter but panics if the
// SuffixFormatter is invalid.
func MustNewSuffixFormatter(name, description string, abbreviate bool, categories []SuffixCategory, separator string) SuffixFormatter {
	formatter, err := NewSuffixFormatter(name, description, abbreviate, categories, separator)

	if err != nil {
		panic(err)
	}

	return formatter
}
