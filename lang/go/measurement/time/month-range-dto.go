package time

// Source of truth: domain-model/measurement/time/month-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// MonthRangeDto is the data transfer object for MonthRange. MonthRange holds no
// other Entities, so MonthRangeDto has the same fields.
type MonthRangeDto struct {
	Id     id.ID   `json:"id"`
	Months []Month `json:"months"`
}

// Validate applies the MonthRange rules; see MonthRange.Validate.
func (this MonthRangeDto) Validate() error {
	return MonthRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this MonthRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(MonthRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// MonthRangeDto, with the same rules as MonthRange.UnmarshalJSON.
// A JSON null leaves the MonthRangeDto unchanged.
func (this *MonthRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model MonthRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = MonthRangeDto(model)
	return nil
}

// ToModel returns the validated MonthRange for this MonthRangeDto.
func (this MonthRangeDto) ToModel() (MonthRange, error) {
	model := MonthRange(this)

	if err := model.Validate(); err != nil {
		return MonthRange{}, err
	}

	return model, nil
}

// ToDto returns the MonthRangeDto for this MonthRange.
func (this MonthRange) ToDto() MonthRangeDto {
	return MonthRangeDto(this)
}
