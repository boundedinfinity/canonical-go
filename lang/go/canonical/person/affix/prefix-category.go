package affix

// Source of truth: canonical-entities/docs/person/affix/prefix-category.md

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
	prefixCategoryNameValidation = validation.String[string]("name").Min(1).Max(30)

	// ErrInvalidPrefixCategory is wrapped by every PrefixCategory validation error.
	ErrInvalidPrefixCategory = errorer.New("invalid prefix category")

	errPrefixCategoryIdFn          = errorer.Func(ErrInvalidPrefixCategory, ErrId)
	errPrefixCategoryNameFn        = errorer.Func(ErrInvalidPrefixCategory, ErrName)
	errPrefixCategoryDescriptionFn = errorer.Func(ErrInvalidPrefixCategory, ErrDescription)
)

// PrefixCategory is a group of related Prefixes, such as Common or Honorific.
type PrefixCategory struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidPrefixCategory and the field's sentinel (ErrName,
// etc.). Lengths are counted in characters (runes), not bytes.
func (this PrefixCategory) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errPrefixCategoryIdFn("%w", err))
	}

	if err := prefixCategoryNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errPrefixCategoryNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errPrefixCategoryDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PrefixCategory) MarshalJSON() ([]byte, error) {
	type alias PrefixCategory
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PrefixCategory. The receiver is unchanged on error or JSON null.
func (this *PrefixCategory) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrefixCategory
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	category := PrefixCategory(decoded)

	if err := category.Validate(); err != nil {
		return err
	}

	*this = category
	return nil
}

// NewPrefixCategory returns a validated PrefixCategory with a new ID. The
// description is trimmed, and an empty one is treated as not present.
func NewPrefixCategory(name, desc string) (PrefixCategory, error) {
	category := PrefixCategory{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := category.Validate(); err != nil {
		return PrefixCategory{}, err
	}

	return category, nil
}

// MustNewPrefixCategory is like NewPrefixCategory but panics if the
// PrefixCategory is invalid.
func MustNewPrefixCategory(name, desc string) PrefixCategory {
	category, err := NewPrefixCategory(name, desc)

	if err != nil {
		panic(err)
	}

	return category
}
