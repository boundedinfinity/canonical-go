package name

// Source of truth: canonical-entities/docs/person/name/categorized-name.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CategorizedNameDto is the data transfer object for CategorizedName. Name and
// Category hold the IDs of the Name and NameCategory records instead of the
// records. Active Period is a Date Time Range, which holds no entity
// references, so it is copied as-is.
type CategorizedNameDto struct {
	Id           id.ID                               `json:"id"`
	Name         id.ID                               `json:"name"`
	Category     id.ID                               `json:"category"`
	ActivePeriod optioner.Option[time.DateTimeRange] `json:"active-period,omitzero"`
}

// Validate applies the CategorizedName rules, with Name and Category checked
// as IDs. Each failure wraps ErrCategorizedName and the field's
// sentinel.
func (this CategorizedNameDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errCategorizedNameIdFn("%w", err))
	}

	if err := this.Name.Validate(); err != nil {
		errs = append(errs, errCategorizedNameNameFn("%w", err))
	}

	if err := this.Category.Validate(); err != nil {
		errs = append(errs, errCategorizedNameCategoryFn("%w", err))
	}

	if this.ActivePeriod.Defined() {
		if err := this.ActivePeriod.Get().Validate(); err != nil {
			errs = append(errs, errCategorizedNameActivePeriodFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CategorizedNameDto) MarshalJSON() ([]byte, error) {
	type alias CategorizedNameDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CategorizedNameDto. The receiver is unchanged on error or JSON null.
func (this *CategorizedNameDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CategorizedNameDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CategorizedNameDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Name and Category and returns the validated
// CategorizedName. Every resolution failure is reported and wraps
// resolve.ErrResolve.
func (this CategorizedNameDto) ToModel(
	names resolve.Resolver[id.ID, Name],
	categories resolve.Resolver[id.ID, NameCategory],
) (CategorizedName, error) {
	if err := this.Validate(); err != nil {
		return CategorizedName{}, err
	}

	var errs []error

	name, err := resolve.One(names, this.Name)

	if err != nil {
		errs = append(errs, fmt.Errorf("name %w", err))
	}

	category, err := resolve.One(categories, this.Category)

	if err != nil {
		errs = append(errs, fmt.Errorf("category %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return CategorizedName{}, err
	}

	categorized := CategorizedName{
		Id:           this.Id,
		Name:         name,
		Category:     category,
		ActivePeriod: this.ActivePeriod,
	}

	if err := categorized.Validate(); err != nil {
		return CategorizedName{}, err
	}

	return categorized, nil
}

// ToDto returns the CategorizedNameDto for this CategorizedName.
func (this CategorizedName) ToDto() CategorizedNameDto {
	return CategorizedNameDto{
		Id:           this.Id,
		Name:         this.Name.Id,
		Category:     this.Category.Id,
		ActivePeriod: this.ActivePeriod,
	}
}
