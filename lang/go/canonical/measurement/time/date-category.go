package time

// Source of truth: canonical-entities/docs/measurement/time/date-category.md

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
	dateCategoryNameValidation = validation.String[string]("name").Min(1).Max(30)

	// ErrInvalidDateCategory is wrapped by every DateCategory validation
	// error. The field sentinel ErrName is shared within the package.
	ErrInvalidDateCategory = errorer.New("invalid date category")
	ErrDescription         = errorer.New("description")

	errDateCategoryIdFn          = errorer.Func(ErrInvalidDateCategory, id.ErrInvalid)
	errDateCategoryNameFn        = errorer.Func(ErrInvalidDateCategory, ErrName)
	errDateCategoryDescriptionFn = errorer.Func(ErrInvalidDateCategory, ErrDescription)
)

// DateCategory is the kind of Date something is, such as a birth date, a death
// date or a wedding anniversary.
type DateCategory struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidDateCategory and the field's sentinel. Lengths are
// counted in characters (runes), not bytes.
func (this DateCategory) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errDateCategoryIdFn("%w", err))
	}

	if err := dateCategoryNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errDateCategoryNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDateCategoryDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this DateCategory) MarshalJSON() ([]byte, error) {
	type alias DateCategory
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DateCategory. The receiver is unchanged on error or JSON null.
func (this *DateCategory) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DateCategory
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	category := DateCategory(decoded)

	if err := category.Validate(); err != nil {
		return err
	}

	*this = category
	return nil
}

// NewDateCategory returns a validated DateCategory with a new ID. The
// description is trimmed, and an empty one is treated as not present.
func NewDateCategory(name, desc string) (DateCategory, error) {
	category := DateCategory{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := category.Validate(); err != nil {
		return DateCategory{}, err
	}

	return category, nil
}

// MustNewDateCategory is like NewDateCategory but panics if the DateCategory
// is invalid.
func MustNewDateCategory(name, desc string) DateCategory {
	category, err := NewDateCategory(name, desc)

	if err != nil {
		panic(err)
	}

	return category
}
