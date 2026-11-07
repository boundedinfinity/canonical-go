package time

// Source of truth: domain-model/measurement/time/hour-of-day-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// HourOfDayRangeDto is the data transfer object for HourOfDayRange.
// HourOfDayRange holds no other Entities, so HourOfDayRangeDto has the same
// fields.
type HourOfDayRangeDto struct {
	Id    id.ID     `json:"id"`
	Start HourOfDay `json:"start"`
	End   HourOfDay `json:"end"`
}

// Validate applies the HourOfDayRange rules; see HourOfDayRange.Validate.
func (this HourOfDayRangeDto) Validate() error {
	return HourOfDayRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(HourOfDayRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HourOfDayRangeDto, with the same rules as HourOfDayRange.UnmarshalJSON.
// A JSON null leaves the HourOfDayRangeDto unchanged.
func (this *HourOfDayRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model HourOfDayRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = HourOfDayRangeDto(model)
	return nil
}

// ToModel returns the validated HourOfDayRange for this HourOfDayRangeDto.
func (this HourOfDayRangeDto) ToModel() (HourOfDayRange, error) {
	model := HourOfDayRange(this)

	if err := model.Validate(); err != nil {
		return HourOfDayRange{}, err
	}

	return model, nil
}

// ToDto returns the HourOfDayRangeDto for this HourOfDayRange.
func (this HourOfDayRange) ToDto() HourOfDayRangeDto {
	return HourOfDayRangeDto(this)
}
