package affix

// Source of truth: canonical-entities/docs/person/affix/prefix-category.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PrefixCategoryDto is the data transfer object for PrefixCategory. A
// PrefixCategory refers to no other entity, so the DTO has the same fields,
// and its Validate reuses the model's.
type PrefixCategoryDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the PrefixCategory rules.
func (this PrefixCategoryDto) Validate() error {
	return PrefixCategory(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this PrefixCategoryDto) MarshalJSON() ([]byte, error) {
	type alias PrefixCategoryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PrefixCategoryDto. The receiver is unchanged on error or JSON null.
func (this *PrefixCategoryDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PrefixCategoryDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := PrefixCategoryDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated PrefixCategory for this PrefixCategoryDto.
func (this PrefixCategoryDto) ToModel() (PrefixCategory, error) {
	category := PrefixCategory(this)

	if err := category.Validate(); err != nil {
		return PrefixCategory{}, err
	}

	return category, nil
}

// ToDto returns the PrefixCategoryDto for this PrefixCategory.
func (this PrefixCategory) ToDto() PrefixCategoryDto {
	return PrefixCategoryDto(this)
}
