package time

// Source of truth: canonical-entities/docs/measurement/time/date-category.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// DateCategoryDto is the data transfer object for DateCategory. A DateCategory
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type DateCategoryDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the DateCategory rules.
func (this DateCategoryDto) Validate() error {
	return DateCategory(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DateCategoryDto) MarshalJSON() ([]byte, error) {
	type alias DateCategoryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DateCategoryDto. The receiver is unchanged on error or JSON null.
func (this *DateCategoryDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DateCategoryDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := DateCategoryDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated DateCategory for this DateCategoryDto.
func (this DateCategoryDto) ToModel() (DateCategory, error) {
	category := DateCategory(this)

	if err := category.Validate(); err != nil {
		return DateCategory{}, err
	}

	return category, nil
}

// ToDto returns the DateCategoryDto for this DateCategory.
func (this DateCategory) ToDto() DateCategoryDto {
	return DateCategoryDto(this)
}
