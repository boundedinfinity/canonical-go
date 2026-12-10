package affix

// Source of truth: canonical-entities/docs/person/affix/affix-formatter.md

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// Kind says which affixes an AffixFormatter writes: prefixes or suffixes.
type Kind string

const (
	KindPrefix Kind = "prefix"
	KindSuffix Kind = "suffix"

	abbrFlag = "abbr"
)

var (
	formatterNameValidation       = validation.String[string]("name").Min(1).Max(30)
	formatterSeparatorValidation  = validation.String[string]("separator").Min(1).Max(10)
	formatterCategoriesValidation = validation.Slice[AffixCategory]("categories").Min(1)
	formatterIdsValidation        = validation.Slice[id.ID]("categories").Min(1)

	// patternRegex matches a whole pattern. Group 1 is the kind with the
	// optional ".abbr"; group 2 is the optional category list.
	patternRegex = regexp.MustCompile(`^\{((?:prefix|suffix)(?:\.abbr)?)(?::([^}]+))?\}$`)

	// ErrInvalidFormatter is wrapped by every AffixFormatter validation error.
	// The field sentinels ErrId, ErrName, and ErrDescription are shared with Affix.
	ErrInvalidFormatter = errorer.New("invalid affix formatter")
	ErrKind             = errorer.New("kind")
	ErrCategories       = errorer.New("categories")
	ErrSeparator        = errorer.New("separator")

	// ErrCategoryKind is the cross-field rule: every category must be of the
	// formatter's Kind.
	ErrCategoryKind = errorer.New("category kind")

	// ErrInvalidPattern is wrapped by every pattern parsing error.
	ErrInvalidPattern  = errorer.New("invalid affix pattern")
	ErrPatternKind     = errorer.New("pattern kind")
	ErrPatternCategory = errorer.New("pattern category")

	errFormatterIdFn           = errorer.Func(ErrInvalidFormatter, id.ErrInvalid)
	errFormatterKindFn         = errorer.Func(ErrInvalidFormatter, ErrKind)
	errFormatterNameFn         = errorer.Func(ErrInvalidFormatter, ErrName)
	errFormatterDescriptionFn  = errorer.Func(ErrInvalidFormatter, ErrDescription)
	errFormatterCategoriesFn   = errorer.Func(ErrInvalidFormatter, ErrCategories)
	errFormatterSeparatorFn    = errorer.Func(ErrInvalidFormatter, ErrSeparator)
	errFormatterCategoryKindFn = errorer.Func(ErrInvalidFormatter, ErrCategoryKind)

	errPatternFn         = errorer.Func(ErrInvalidPattern)
	errPatternKindFn     = errorer.Func(ErrInvalidPattern, ErrPatternKind)
	errPatternCategoryFn = errorer.Func(ErrInvalidPattern, ErrPatternCategory)
)

// AffixCategory is a category an AffixFormatter can filter by: a
// PrefixCategory or a SuffixCategory. It is sealed: only those two types
// implement it.
type AffixCategory interface {
	// Kind returns the kind of affix the category belongs to.
	Kind() Kind
	Validate() error
	categoryId() id.ID
	categoryName() string
}

// Kind returns KindPrefix.
func (this PrefixCategory) Kind() Kind { return KindPrefix }

func (this PrefixCategory) categoryId() id.ID    { return this.Id }
func (this PrefixCategory) categoryName() string { return this.Name }

// Kind returns KindSuffix.
func (this SuffixCategory) Kind() Kind { return KindSuffix }

func (this SuffixCategory) categoryId() id.ID    { return this.Id }
func (this SuffixCategory) categoryName() string { return this.Name }

// FormattableAffix is an affix an AffixFormatter can write: a Prefix or a
// Suffix. It is sealed: only those two types implement it.
type FormattableAffix interface {
	// Kind returns the kind of the affix.
	Kind() Kind
	// formattable returns how the affix is written and its category's ID.
	formattable(abbreviate bool) (string, id.ID)
}

// Kind returns KindPrefix.
func (this Prefix) Kind() Kind { return KindPrefix }

func (this Prefix) formattable(abbreviate bool) (string, id.ID) {
	return written(this.Name, this.PrimaryAbbreviation(), abbreviate), this.Category.Id
}

// Kind returns KindSuffix.
func (this Suffix) Kind() Kind { return KindSuffix }

func (this Suffix) formattable(abbreviate bool) (string, id.ID) {
	return written(this.Name, this.PrimaryAbbreviation(), abbreviate), this.Category.Id
}

// written returns an affix's primary abbreviation when abbreviate is true and
// it has one, and otherwise its name.
func written(name string, primary optioner.Option[string], abbreviate bool) string {
	if abbreviate && primary.Defined() {
		return primary.Get()
	}

	return name
}

// AffixFormatter is a named set of rules for writing a list of affixes as one
// string, such as "Dr. Mr." or "Jr. PhD": which categories to keep, whether to
// abbreviate, and what to write between them.
//
// Categories holds PrefixCategory values when Kind is KindPrefix, and
// SuffixCategory values when Kind is KindSuffix. Validate checks this.
type AffixFormatter struct {
	Id          id.ID                                    `json:"id"`
	Kind        Kind                                     `json:"kind"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Abbreviate  bool                                     `json:"abbreviate"`
	Categories  optioner.Option[[]AffixCategory]         `json:"categories,omitzero"`
	Separator   string                                   `json:"separator"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidFormatter and the field's sentinel (ErrKind,
// ErrName, etc.). A category of the wrong kind wraps ErrCategoryKind.
// Lengths are counted in characters (runes), not bytes.
func (this AffixFormatter) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errFormatterIdFn("%w", err))
	}

	if this.Kind != KindPrefix && this.Kind != KindSuffix {
		errs = append(errs, errFormatterKindFn("%q must be one of: %s, %s", this.Kind, KindPrefix, KindSuffix))
	}

	if err := formatterNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errFormatterNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errFormatterDescriptionFn("%w", err))
		}
	}

	if this.Categories.Defined() {
		categories := this.Categories.Get()

		if err := formatterCategoriesValidation.Validate(categories); err != nil {
			errs = append(errs, errFormatterCategoriesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, category := range categories {
			if category == nil {
				errs = append(errs, errFormatterCategoriesFn("[%d] is missing", i))
				continue
			}

			if err := category.Validate(); err != nil {
				errs = append(errs, errFormatterCategoriesFn("[%d] %w", i, err))
			}

			categoryId := category.categoryId()

			if j, ok := seen[categoryId]; ok {
				errs = append(errs, errFormatterCategoriesFn("[%d] repeats [%d] (%s)", i, j, categoryId))
			} else {
				seen[categoryId] = i
			}

			if category.Kind() != this.Kind {
				errs = append(errs, errFormatterCategoryKindFn("categories[%d] is a %s category, but the formatter's kind is %q", i, category.Kind(), this.Kind))
			}
		}
	}

	if err := formatterSeparatorValidation.Validate(this.Separator); err != nil {
		errs = append(errs, errFormatterSeparatorFn("%w", err))
	}

	return errorer.Join(errs...)
}

// Format writes affixes as one string. Only affixes of the formatter's Kind are
// written. If Categories is present, only affixes in one of those categories
// (matched by Id) are kept. Each kept affix is written, in input order, as its
// primary abbreviation when Abbreviate is true and it has one, and otherwise as
// its name, joined with Separator. An empty input, or one where no affix is
// kept, gives an empty string.
func (this AffixFormatter) Format(affixes []FormattableAffix) string {
	var keep map[id.ID]bool

	if this.Categories.Defined() {
		keep = map[id.ID]bool{}

		for _, category := range this.Categories.Get() {
			keep[category.categoryId()] = true
		}
	}

	var parts []string

	for _, a := range affixes {
		if a == nil || a.Kind() != this.Kind {
			continue
		}

		text, categoryId := a.formattable(this.Abbreviate)

		if keep != nil && !keep[categoryId] {
			continue
		}

		parts = append(parts, text)
	}

	return strings.Join(parts, this.Separator)
}

// Pattern writes the formatter's settings as a pattern: "{", the Kind, ".abbr"
// when Abbreviate is true, then ":" and the category names joined with commas
// when Categories is present, then "}", e.g. "{prefix.abbr:Common}". It is the
// inverse of ParsePattern.
func (this AffixFormatter) Pattern() string {
	var sb strings.Builder

	sb.WriteString("{")
	sb.WriteString(string(this.Kind))

	if this.Abbreviate {
		sb.WriteString(".")
		sb.WriteString(abbrFlag)
	}

	if this.Categories.Defined() {
		names := make([]string, 0, len(this.Categories.Get()))

		for _, category := range this.Categories.Get() {
			names = append(names, category.categoryName())
		}

		sb.WriteString(":")
		sb.WriteString(strings.Join(names, ","))
	}

	sb.WriteString("}")
	return sb.String()
}

// ParsePattern reads a pattern, such as "{prefix.abbr:common}", and returns
// the Abbreviate and Categories it describes. Category names are trimmed and
// compared to the Name of each category in categories, ignoring case;
// categories of another kind than the formatter's are never matched.
//
// It fails, wrapping ErrInvalidPattern, when the pattern doesn't match as a
// whole string. It also wraps ErrPatternKind when the pattern's kind isn't the
// formatter's Kind, and ErrPatternCategory when a name is empty, matches no
// category, matches more than one category, or names a category twice.
func (this AffixFormatter) ParsePattern(pattern string, categories []AffixCategory) (bool, optioner.Option[[]AffixCategory], error) {
	match := patternRegex.FindStringSubmatch(pattern)

	if match == nil {
		return false, optioner.None[[]AffixCategory](), errPatternFn("%q does not match %s", pattern, patternRegex)
	}

	head := strings.Split(match[1], ".")

	if Kind(head[0]) != this.Kind {
		return false, optioner.None[[]AffixCategory](), errPatternKindFn("%q is a %s pattern, expected %s", pattern, head[0], this.Kind)
	}

	abbreviate := len(head) == 2 && head[1] == abbrFlag

	if match[2] == "" {
		return abbreviate, optioner.None[[]AffixCategory](), nil
	}

	var errs []error
	var selected []AffixCategory
	seen := map[id.ID]bool{}

	for _, name := range strings.Split(match[2], ",") {
		name = strings.TrimSpace(name)

		if name == "" {
			errs = append(errs, errPatternCategoryFn("%q has an empty category name", pattern))
			continue
		}

		var found []AffixCategory

		for _, c := range categories {
			if c != nil && c.Kind() == this.Kind && strings.EqualFold(c.categoryName(), name) {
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

		categoryId := found[0].categoryId()

		if seen[categoryId] {
			errs = append(errs, errPatternCategoryFn("%q: category %q is named more than once", pattern, name))
			continue
		}

		seen[categoryId] = true
		selected = append(selected, found[0])
	}

	if err := errorer.Join(errs...); err != nil {
		return false, optioner.None[[]AffixCategory](), err
	}

	return abbreviate, optioner.Some(selected), nil
}

// affixFormatterJSON is the JSON shape of an AffixFormatter, with Categories
// left raw until Kind says which category type to decode it as.
type affixFormatterJSON struct {
	Id          id.ID                                    `json:"id"`
	Kind        Kind                                     `json:"kind"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Abbreviate  bool                                     `json:"abbreviate"`
	Categories  json.RawMessage                          `json:"categories,omitempty"`
	Separator   string                                   `json:"separator"`
}

// MarshalJSON implements json.Marshaler. Each category is written as its
// concrete type.
func (this AffixFormatter) MarshalJSON() ([]byte, error) {
	type alias AffixFormatter
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AffixFormatter. Categories is decoded as PrefixCategory or SuffixCategory
// values according to "kind". The receiver is unchanged on error or JSON null.
func (this *AffixFormatter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var decoded affixFormatterJSON

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	formatter := AffixFormatter{
		Id:          decoded.Id,
		Kind:        decoded.Kind,
		Name:        decoded.Name,
		Description: decoded.Description,
		Abbreviate:  decoded.Abbreviate,
		Separator:   decoded.Separator,
	}

	var errs []error

	if len(decoded.Categories) > 0 && string(decoded.Categories) != "null" {
		categories, err := decodeCategories(decoded.Kind, decoded.Categories)

		if err != nil {
			errs = append(errs, err)
		} else {
			formatter.Categories = optioner.Some(categories)
		}
	}

	errs = append(errs, formatter.Validate())

	if err := errorer.Join(errs...); err != nil {
		return err
	}

	*this = formatter
	return nil
}

// decodeCategories decodes a JSON array of categories of the given kind.
func decodeCategories(kind Kind, data json.RawMessage) ([]AffixCategory, error) {
	switch kind {
	case KindPrefix:
		var prefixes []PrefixCategory

		if err := json.Unmarshal(data, &prefixes); err != nil {
			return nil, errFormatterCategoriesFn("%w", err)
		}

		categories := make([]AffixCategory, len(prefixes))

		for i, c := range prefixes {
			categories[i] = c
		}

		return categories, nil
	case KindSuffix:
		var suffixes []SuffixCategory

		if err := json.Unmarshal(data, &suffixes); err != nil {
			return nil, errFormatterCategoriesFn("%w", err)
		}

		categories := make([]AffixCategory, len(suffixes))

		for i, c := range suffixes {
			categories[i] = c
		}

		return categories, nil
	default:
		return nil, errFormatterCategoriesFn("cannot be decoded for kind %q", kind)
	}
}

// NewAffixFormatter returns a validated AffixFormatter with a new ID. The
// description is trimmed, and an empty one is treated as not present. An empty
// categories slice is treated as no category filter.
func NewAffixFormatter(kind Kind, name, desc string, abbreviate bool, categories []AffixCategory, separator string) (AffixFormatter, error) {
	formatter := AffixFormatter{
		Id:          id.Random(),
		Kind:        kind,
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Abbreviate:  abbreviate,
		Categories:  optioner.OfSlice(categories),
		Separator:   separator,
	}

	if err := formatter.Validate(); err != nil {
		return AffixFormatter{}, err
	}

	return formatter, nil
}

// MustNewAffixFormatter is like NewAffixFormatter but panics if the
// AffixFormatter is invalid.
func MustNewAffixFormatter(kind Kind, name, desc string, abbreviate bool, categories []AffixCategory, separator string) AffixFormatter {
	formatter, err := NewAffixFormatter(kind, name, desc, abbreviate, categories, separator)

	if err != nil {
		panic(err)
	}

	return formatter
}
