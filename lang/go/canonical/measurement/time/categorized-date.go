package time

// Source of truth: canonical-entities/docs/measurement/time/categorized-date.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidCategorizedDate is wrapped by every CategorizedDate validation
	// error. The field sentinels ErrDate and ErrCategory are shared within the
	// package.
	ErrInvalidCategorizedDate = errorer.New("invalid categorized date")
	ErrCategory               = errorer.New("category")

	errCategorizedDateIdFn       = errorer.Func(ErrInvalidCategorizedDate, id.ErrInvalid)
	errCategorizedDateDateFn     = errorer.Func(ErrInvalidCategorizedDate, ErrDate)
	errCategorizedDateCategoryFn = errorer.Func(ErrInvalidCategorizedDate, ErrCategory)
)

// CategorizedDate is a Date together with its DateCategory, such as 1990-07-14
// as a Birth date. It doesn't own the Category.
type CategorizedDate struct {
	Id       id.ID        `json:"id"`
	Date     Date         `json:"date"`
	Category DateCategory `json:"category"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidCategorizedDate and the field's sentinel, plus the
// nested model's own errors.
func (this CategorizedDate) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errCategorizedDateIdFn("%w", err))
	}

	if err := this.Date.Validate(); err != nil {
		errs = append(errs, errCategorizedDateDateFn("%w", err))
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errCategorizedDateCategoryFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CategorizedDate) MarshalJSON() ([]byte, error) {
	type alias CategorizedDate
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CategorizedDate. The receiver is unchanged on error or JSON null.
func (this *CategorizedDate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CategorizedDate
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	categorized := CategorizedDate(decoded)

	if err := categorized.Validate(); err != nil {
		return err
	}

	*this = categorized
	return nil
}

// NewCategorizedDate returns a validated CategorizedDate with a new ID.
func NewCategorizedDate(date Date, category DateCategory) (CategorizedDate, error) {
	categorized := CategorizedDate{
		Id:       id.Random(),
		Date:     date,
		Category: category,
	}

	if err := categorized.Validate(); err != nil {
		return CategorizedDate{}, err
	}

	return categorized, nil
}

// MustNewCategorizedDate is like NewCategorizedDate but panics if the
// CategorizedDate is invalid.
func MustNewCategorizedDate(date Date, category DateCategory) CategorizedDate {
	categorized, err := NewCategorizedDate(date, category)

	if err != nil {
		panic(err)
	}

	return categorized
}
