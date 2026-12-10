package name

// Source of truth: canonical-entities/docs/person/name/name-category.md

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
	nameCategoryNameValidation = validation.String[string]("name").Min(1).Max(30)

	// ErrInvalidNameCategory is wrapped by every NameCategory validation error.
	// The field sentinels ErrId, ErrName and ErrDescription are shared within
	// the package.
	ErrInvalidNameCategory = errorer.New("invalid name category")

	errNameCategoryIdFn          = errorer.Func(ErrInvalidNameCategory, id.ErrInvalid)
	errNameCategoryNameFn        = errorer.Func(ErrInvalidNameCategory, ErrName)
	errNameCategoryDescriptionFn = errorer.Func(ErrInvalidNameCategory, ErrDescription)
)

// NameCategory is the kind of Name a person goes by, such as a legal name, a
// nickname, a pen name or a stage name.
type NameCategory struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidNameCategory and the field's sentinel. Lengths are
// counted in characters (runes), not bytes.
func (this NameCategory) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNameCategoryIdFn("%w", err))
	}

	if err := nameCategoryNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameCategoryNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errNameCategoryDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NameCategory) MarshalJSON() ([]byte, error) {
	type alias NameCategory
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameCategory. The receiver is unchanged on error or JSON null.
func (this *NameCategory) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameCategory
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	category := NameCategory(decoded)

	if err := category.Validate(); err != nil {
		return err
	}

	*this = category
	return nil
}

// NewNameCategory returns a validated NameCategory with a new ID. The
// description is trimmed, and an empty one is treated as not present.
func NewNameCategory(name, desc string) (NameCategory, error) {
	category := NameCategory{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := category.Validate(); err != nil {
		return NameCategory{}, err
	}

	return category, nil
}

// MustNewNameCategory is like NewNameCategory but panics if the NameCategory
// is invalid.
func MustNewNameCategory(name, desc string) NameCategory {
	category, err := NewNameCategory(name, desc)

	if err != nil {
		panic(err)
	}

	return category
}
