package affix

// Source of truth: canonical-entities/docs/person/affix/suffix-category.md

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
	suffixCategoryNameValidation = validation.String[string]("name").Min(1).Max(30)

	// ErrInvalidSuffixCategory is wrapped by every SuffixCategory validation error.
	ErrInvalidSuffixCategory = errorer.New("invalid suffix category")

	errSuffixCategoryIdFn          = errorer.Func(ErrInvalidSuffixCategory, ErrId)
	errSuffixCategoryNameFn        = errorer.Func(ErrInvalidSuffixCategory, ErrName)
	errSuffixCategoryDescriptionFn = errorer.Func(ErrInvalidSuffixCategory, ErrDescription)
)

// SuffixCategory is a group of related Suffixes, such as Generational or Academic Degree.
type SuffixCategory struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidSuffixCategory and the field's sentinel (ErrName,
// etc.). Lengths are counted in characters (runes), not bytes.
func (this SuffixCategory) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errSuffixCategoryIdFn("%w", err))
	}

	if err := suffixCategoryNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errSuffixCategoryNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errSuffixCategoryDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this SuffixCategory) MarshalJSON() ([]byte, error) {
	type alias SuffixCategory
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// SuffixCategory. The receiver is unchanged on error or JSON null.
func (this *SuffixCategory) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SuffixCategory
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	category := SuffixCategory(decoded)

	if err := category.Validate(); err != nil {
		return err
	}

	*this = category
	return nil
}

// NewSuffixCategory returns a validated SuffixCategory with a new ID. The
// description is trimmed, and an empty one is treated as not present.
func NewSuffixCategory(name, desc string) (SuffixCategory, error) {
	category := SuffixCategory{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := category.Validate(); err != nil {
		return SuffixCategory{}, err
	}

	return category, nil
}

// MustNewSuffixCategory is like NewSuffixCategory but panics if the
// SuffixCategory is invalid.
func MustNewSuffixCategory(name, desc string) SuffixCategory {
	category, err := NewSuffixCategory(name, desc)

	if err != nil {
		panic(err)
	}

	return category
}
