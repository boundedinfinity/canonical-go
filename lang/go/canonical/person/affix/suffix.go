package affix

// Source of truth: canonical-entities/docs/person/affix/suffix.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	suffixNameValidation          = validation.String[string]("name").Min(1).Max(50)
	suffixAbbreviationValidation  = validation.String[string]("abbreviation").Min(1).Max(10)
	suffixAbbreviationsValidation = validation.Slice[string]("abbreviations").Min(1).Each(suffixAbbreviationValidation)

	// ErrInvalidSuffix is wrapped by every Suffix validation error.
	ErrInvalidSuffix = errorer.New("invalid suffix")

	errSuffixIdFn            = errorer.Func(ErrInvalidSuffix, ErrId)
	errSuffixNameFn          = errorer.Func(ErrInvalidSuffix, ErrName)
	errSuffixAbbreviationsFn = errorer.Func(ErrInvalidSuffix, ErrAbbreviations)
	errSuffixDescriptionFn   = errorer.Func(ErrInvalidSuffix, ErrDescription)
	errSuffixCategoryFn      = errorer.Func(ErrInvalidSuffix, ErrCategory)
)

// Suffix is a designation written after a person's name, such as Junior (Jr.)
// or Bachelor of Science (BS), to tell apart family members with the same name
// or show a degree they hold. Category refers to a SuffixCategory that
// exists on its own; the Suffix doesn't own it.
type Suffix struct {
	Id            id.ID                                    `json:"id"`
	Name          string                                   `json:"name"`
	Abbreviations optioner.Option[[]string]                `json:"abbreviations,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
	Category      SuffixCategory                           `json:"category"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidSuffix and the field's sentinel (ErrName, etc.). A
// category failure wraps ErrCategory and the category's own errors. Lengths
// are counted in characters (runes), not bytes.
func (this Suffix) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errSuffixIdFn("%w", err))
	}

	if err := suffixNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errSuffixNameFn("%w", err))
	}

	if this.Abbreviations.Defined() {
		abbreviations := this.Abbreviations.Get()

		if err := suffixAbbreviationsValidation.Validate(abbreviations); err != nil {
			errs = append(errs, errSuffixAbbreviationsFn("%w", err))
		}

		seen := map[string]int{}

		for i, abbreviation := range abbreviations {
			if j, ok := seen[abbreviation]; ok {
				errs = append(errs, errSuffixAbbreviationsFn("[%d] %q repeats [%d]", i, abbreviation, j))
			} else {
				seen[abbreviation] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errSuffixDescriptionFn("%w", err))
		}
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errSuffixCategoryFn("%w", err))
	}

	return errorer.Join(errs...)
}

// PrimaryAbbreviation returns the first abbreviation, if there are any.
func (this Suffix) PrimaryAbbreviation() optioner.Option[string] {
	if this.Abbreviations.Defined() && len(this.Abbreviations.Get()) > 0 {
		return optioner.Some(this.Abbreviations.Get()[0])
	}

	return optioner.None[string]()
}

// MarshalJSON implements json.Marshaler.
func (this Suffix) MarshalJSON() ([]byte, error) {
	type alias Suffix
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Suffix.
// The receiver is unchanged on error or JSON null.
func (this *Suffix) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Suffix
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	suffix := Suffix(decoded)

	if err := suffix.Validate(); err != nil {
		return err
	}

	*this = suffix
	return nil
}

// NewSuffix returns a validated Suffix with a new ID. An empty abbreviations
// slice is treated as not present. The description is trimmed, and an empty
// one is treated as not present.
func NewSuffix(name string, abbreviations []string, desc string, category SuffixCategory) (Suffix, error) {
	suffix := Suffix{
		Id:            id.Random(),
		Name:          name,
		Abbreviations: optioner.OfSlice(abbreviations),
		Description:   optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Category:      category,
	}

	if err := suffix.Validate(); err != nil {
		return Suffix{}, err
	}

	return suffix, nil
}

// MustNewSuffix is like NewSuffix but panics if the Suffix is invalid.
func MustNewSuffix(name string, abbreviations []string, desc string, category SuffixCategory) Suffix {
	suffix, err := NewSuffix(name, abbreviations, desc, category)

	if err != nil {
		panic(err)
	}

	return suffix
}
