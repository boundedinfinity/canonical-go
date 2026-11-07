package time

// Source of truth: domain-model/measurement/time/datetime-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// DateTimeRangeDto is the data transfer object for DateTimeRange. DateTimeRange
// holds no other Entities, so DateTimeRangeDto has the same fields.
type DateTimeRangeDto struct {
	Id    id.ID    `json:"id"`
	Start DateTime `json:"start"`
	End   DateTime `json:"end"`
}

// Validate applies the DateTimeRange rules; see DateTimeRange.Validate.
func (this DateTimeRangeDto) Validate() error {
	return DateTimeRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DateTimeRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(DateTimeRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DateTimeRangeDto, with the same rules as DateTimeRange.UnmarshalJSON.
// A JSON null leaves the DateTimeRangeDto unchanged.
func (this *DateTimeRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model DateTimeRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = DateTimeRangeDto(model)
	return nil
}

// ToModel returns the validated DateTimeRange for this DateTimeRangeDto.
func (this DateTimeRangeDto) ToModel() (DateTimeRange, error) {
	model := DateTimeRange(this)

	if err := model.Validate(); err != nil {
		return DateTimeRange{}, err
	}

	return model, nil
}

// ToDto returns the DateTimeRangeDto for this DateTimeRange.
func (this DateTimeRange) ToDto() DateTimeRangeDto {
	return DateTimeRangeDto(this)
}
