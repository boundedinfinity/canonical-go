package time

// Source of truth: canonical-entities/docs/measurement/time/hour-of-day-range.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// HourOfDayRangeDto is the data transfer object for HourOfDayRange. The range
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type HourOfDayRangeDto struct {
	Id    id.ID     `json:"id"`
	Start HourOfDay `json:"start"`
	End   HourOfDay `json:"end"`
}

// Validate applies the HourOfDayRange rules.
func (this HourOfDayRangeDto) Validate() error {
	return HourOfDayRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayRangeDto) MarshalJSON() ([]byte, error) {
	type alias HourOfDayRangeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HourOfDayRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDayRangeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHourOfDayRangeFn("%w", err)
	}

	dto := HourOfDayRangeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated HourOfDayRange for this DTO.
func (this HourOfDayRangeDto) ToModel() (HourOfDayRange, error) {
	r := HourOfDayRange(this)

	if err := r.Validate(); err != nil {
		return HourOfDayRange{}, err
	}

	return r, nil
}

// ToDto returns the HourOfDayRangeDto for this HourOfDayRange.
func (this HourOfDayRange) ToDto() HourOfDayRangeDto {
	return HourOfDayRangeDto(this)
}
