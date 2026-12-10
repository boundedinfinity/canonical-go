package name

// Source of truth: canonical-entities/docs/person/name/name-category.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// NameCategoryDto is the data transfer object for NameCategory. A
// NameCategory refers to no other entity, so the DTO has the same fields, and
// its Validate reuses the model's.
type NameCategoryDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the NameCategory rules.
func (this NameCategoryDto) Validate() error {
	return NameCategory(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this NameCategoryDto) MarshalJSON() ([]byte, error) {
	type alias NameCategoryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameCategoryDto. The receiver is unchanged on error or JSON null.
func (this *NameCategoryDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameCategoryDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := NameCategoryDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated NameCategory for this NameCategoryDto.
func (this NameCategoryDto) ToModel() (NameCategory, error) {
	category := NameCategory(this)

	if err := category.Validate(); err != nil {
		return NameCategory{}, err
	}

	return category, nil
}

// ToDto returns the NameCategoryDto for this NameCategory.
func (this NameCategory) ToDto() NameCategoryDto {
	return NameCategoryDto(this)
}
