package time

// Source of truth: domain-model/measurement/time/date-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// DateRangeDto is the data transfer object for DateRange. DateRange holds no
// other Entities, so DateRangeDto has the same fields.
type DateRangeDto struct {
	Id    id.ID `json:"id"`
	Start Date  `json:"start"`
	End   Date  `json:"end"`
}

// Validate applies the DateRange rules; see DateRange.Validate.
func (this DateRangeDto) Validate() error {
	return DateRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DateRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(DateRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DateRangeDto, with the same rules as DateRange.UnmarshalJSON.
// A JSON null leaves the DateRangeDto unchanged.
func (this *DateRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model DateRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = DateRangeDto(model)
	return nil
}

// ToModel returns the validated DateRange for this DateRangeDto.
func (this DateRangeDto) ToModel() (DateRange, error) {
	model := DateRange(this)

	if err := model.Validate(); err != nil {
		return DateRange{}, err
	}

	return model, nil
}

// ToDto returns the DateRangeDto for this DateRange.
func (this DateRange) ToDto() DateRangeDto {
	return DateRangeDto(this)
}
