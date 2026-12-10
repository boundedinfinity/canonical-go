package affix

// Source of truth: canonical-entities/docs/person/affix/prefix.md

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
	prefixNameValidation          = validation.String[string]("name").Min(1).Max(50)
	prefixAbbreviationValidation  = validation.String[string]("abbreviation").Min(1).Max(10)
	prefixAbbreviationsValidation = validation.Slice[string]("abbreviations").Min(1).Each(prefixAbbreviationValidation)

	// ErrInvalidPrefix is wrapped by every Prefix validation error.
	ErrInvalidPrefix = errorer.New("invalid prefix")

	errPrefixIdFn            = errorer.Func(ErrInvalidPrefix, ErrId)
	errPrefixNameFn          = errorer.Func(ErrInvalidPrefix, ErrName)
	errPrefixAbbreviationsFn = errorer.Func(ErrInvalidPrefix, ErrAbbreviations)
	errPrefixDescriptionFn   = errorer.Func(ErrInvalidPrefix, ErrDescription)
	errPrefixCategoryFn      = errorer.Func(ErrInvalidPrefix, ErrCategory)
)

// Prefix is a title written before a person's name, such as Mister (Mr.) or
// Dame, to address or refer to them. Category refers to a PrefixCategory that
// exists on its own; the Prefix doesn't own it.
type Prefix struct {
	Id            id.ID                                    `json:"id"`
	Name          string                                   `json:"name"`
	Abbreviations optioner.Option[[]string]                `json:"abbreviations,omitzero"`
	Description   optioner.Option[description.Description] `json:"description,omitzero"`
	Category      PrefixCategory                           `json:"category"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidPrefix and the field's sentinel (ErrName, etc.). A
// category failure wraps ErrCategory and the category's own errors. Lengths
// are counted in characters (runes), not bytes.
func (this Prefix) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errPrefixIdFn("%w", err))
	}

	if err := prefixNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errPrefixNameFn("%w", err))
	}

	if this.Abbreviations.Defined() {
		abbreviations := this.Abbreviations.Get()

		if err := prefixAbbreviationsValidation.Validate(abbreviations); err != nil {
			errs = append(errs, errPrefixAbbreviationsFn("%w", err))
		}

		seen := map[string]int{}

		for i, abbreviation := range abbreviations {
			if j, ok := seen[abbreviation]; ok {
				errs = append(errs, errPrefixAbbreviationsFn("[%d] %q repeats [%d]", i, abbreviation, j))
			} else {
				seen[abbreviation] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errPrefixDescriptionFn("%w", err))
		}
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errPrefixCategoryFn("%w", err))
	}

	return errorer.Join(errs...)
}

// PrimaryAbbreviation returns the first abbreviation, if there are any.
func (this Prefix) PrimaryAbbreviation() optioner.Option[string] {
	if this.Abbreviations.Defined() && len(this.Abbreviations.Get()) > 0 {
		return optioner.Some(this.Abbreviations.Get()[0])
	}

	return optioner.None[string]()
}

// MarshalJSON implements json.Marshaler.
func (this Prefix) MarshalJSON() ([]byte, error) {
	type alias Prefix
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Prefix.
// The receiver is unchanged on error or JSON null.
func (this *Prefix) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Prefix
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	prefix := Prefix(decoded)

	if err := prefix.Validate(); err != nil {
		return err
	}

	*this = prefix
	return nil
}

// NewPrefix returns a validated Prefix with a new ID. An empty abbreviations
// slice is treated as not present. The description is trimmed, and an empty
// one is treated as not present.
func NewPrefix(name string, abbreviations []string, desc string, category PrefixCategory) (Prefix, error) {
	prefix := Prefix{
		Id:            id.Random(),
		Name:          name,
		Abbreviations: optioner.OfSlice(abbreviations),
		Description:   optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Category:      category,
	}

	if err := prefix.Validate(); err != nil {
		return Prefix{}, err
	}

	return prefix, nil
}

// MustNewPrefix is like NewPrefix but panics if the Prefix is invalid.
func MustNewPrefix(name string, abbreviations []string, desc string, category PrefixCategory) Prefix {
	prefix, err := NewPrefix(name, abbreviations, desc, category)

	if err != nil {
		panic(err)
	}

	return prefix
}
