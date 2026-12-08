package name

// Source of truth: canonical-entities/docs/person/name/categorized-name.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/errorer"
)

// CategorizedNameDto is the data transfer object for CategorizedName. Name and
// Category hold the IDs of the Name and NameCategory records instead of the
// records.
type CategorizedNameDto struct {
	Id       id.ID `json:"id"`
	Name     id.ID `json:"name"`
	Category id.ID `json:"category"`
}

// Validate applies the CategorizedName rules, with Name and Category checked
// as IDs. Each failure wraps ErrCategorizedName and the field's sentinel.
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
// resolver.ErrResolve.
func (this CategorizedNameDto) ToModel(
	names resolver.Resolver[id.ID, Name],
	categories resolver.Resolver[id.ID, NameCategory],
) (CategorizedName, error) {
	if err := this.Validate(); err != nil {
		return CategorizedName{}, err
	}

	var errs []error

	name, err := resolver.One(names, this.Name)

	if err != nil {
		errs = append(errs, fmt.Errorf("name %w", err))
	}

	category, err := resolver.One(categories, this.Category)

	if err != nil {
		errs = append(errs, fmt.Errorf("category %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return CategorizedName{}, err
	}

	categorized := CategorizedName{
		Id:       this.Id,
		Name:     name,
		Category: category,
	}

	if err := categorized.Validate(); err != nil {
		return CategorizedName{}, err
	}

	return categorized, nil
}

// ToDto returns the CategorizedNameDto for this CategorizedName.
func (this CategorizedName) ToDto() CategorizedNameDto {
	return CategorizedNameDto{
		Id:       this.Id,
		Name:     this.Name.Id,
		Category: this.Category.Id,
	}
}
