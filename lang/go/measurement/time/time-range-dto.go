package time

// Source of truth: domain-model/measurement/time/time-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// TimeRangeDto is the data transfer object for TimeRange. TimeRange holds no
// other Entities, so TimeRangeDto has the same fields.
type TimeRangeDto struct {
	Id    id.ID `json:"id"`
	Start Time  `json:"start"`
	End   Time  `json:"end"`
}

// Validate applies the TimeRange rules; see TimeRange.Validate.
func (this TimeRangeDto) Validate() error {
	return TimeRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this TimeRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(TimeRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// TimeRangeDto, with the same rules as TimeRange.UnmarshalJSON.
// A JSON null leaves the TimeRangeDto unchanged.
func (this *TimeRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model TimeRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = TimeRangeDto(model)
	return nil
}

// ToModel returns the validated TimeRange for this TimeRangeDto.
func (this TimeRangeDto) ToModel() (TimeRange, error) {
	model := TimeRange(this)

	if err := model.Validate(); err != nil {
		return TimeRange{}, err
	}

	return model, nil
}

// ToDto returns the TimeRangeDto for this TimeRange.
func (this TimeRange) ToDto() TimeRangeDto {
	return TimeRangeDto(this)
}
