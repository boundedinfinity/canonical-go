package affix

// Source of truth: canonical-entities/docs/person/affix/suffix-category.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SuffixCategoryDto is the data transfer object for SuffixCategory. A
// SuffixCategory refers to no other entity, so the DTO has the same fields,
// and its Validate reuses the model's.
type SuffixCategoryDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the SuffixCategory rules.
func (this SuffixCategoryDto) Validate() error {
	return SuffixCategory(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this SuffixCategoryDto) MarshalJSON() ([]byte, error) {
	type alias SuffixCategoryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// SuffixCategoryDto. The receiver is unchanged on error or JSON null.
func (this *SuffixCategoryDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SuffixCategoryDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SuffixCategoryDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated SuffixCategory for this SuffixCategoryDto.
func (this SuffixCategoryDto) ToModel() (SuffixCategory, error) {
	category := SuffixCategory(this)

	if err := category.Validate(); err != nil {
		return SuffixCategory{}, err
	}

	return category, nil
}

// ToDto returns the SuffixCategoryDto for this SuffixCategory.
func (this SuffixCategory) ToDto() SuffixCategoryDto {
	return SuffixCategoryDto(this)
}
