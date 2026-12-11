package time

// Source of truth: canonical-entities/docs/measurement/time/categorized-date.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// CategorizedDateDto is the data transfer object for CategorizedDate. Category
// holds the ID of the DateCategory instead of the category itself. Date is a
// canonical-primitive, so it is copied as-is.
type CategorizedDateDto struct {
	Id       id.ID `json:"id"`
	Date     Date  `json:"date"`
	Category id.ID `json:"category"`
}

// Validate applies the CategorizedDate rules, with Category checked as an ID.
// Each failure wraps ErrInvalidCategorizedDate and the field's sentinel.
func (this CategorizedDateDto) Validate() error {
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
func (this CategorizedDateDto) MarshalJSON() ([]byte, error) {
	type alias CategorizedDateDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CategorizedDateDto. The receiver is unchanged on error or JSON null.
func (this *CategorizedDateDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CategorizedDateDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CategorizedDateDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Category and returns the validated CategorizedDate. A
// resolution failure wraps resolve.ErrResolve.
func (this CategorizedDateDto) ToModel(categories resolve.Resolver[id.ID, DateCategory]) (CategorizedDate, error) {
	if err := this.Validate(); err != nil {
		return CategorizedDate{}, err
	}

	category, err := resolve.One(categories, this.Category)

	if err != nil {
		return CategorizedDate{}, fmt.Errorf("category %w", err)
	}

	categorized := CategorizedDate{
		Id:       this.Id,
		Date:     this.Date,
		Category: category,
	}

	if err := categorized.Validate(); err != nil {
		return CategorizedDate{}, err
	}

	return categorized, nil
}

// ToDto returns the CategorizedDateDto for this CategorizedDate.
func (this CategorizedDate) ToDto() CategorizedDateDto {
	return CategorizedDateDto{
		Id:       this.Id,
		Date:     this.Date,
		Category: this.Category.Id,
	}
}
