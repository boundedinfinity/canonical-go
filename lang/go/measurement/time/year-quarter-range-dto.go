package time

// Source of truth: domain-model/measurement/time/year-quarter-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// YearQuarterRangeDto is the data transfer object for YearQuarterRange.
// YearQuarterRange holds no other Entities, so YearQuarterRangeDto has the same
// fields.
type YearQuarterRangeDto struct {
	Id    id.ID       `json:"id"`
	Start YearQuarter `json:"start"`
	End   YearQuarter `json:"end"`
}

// Validate applies the YearQuarterRange rules; see YearQuarterRange.Validate.
func (this YearQuarterRangeDto) Validate() error {
	return YearQuarterRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(YearQuarterRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearQuarterRangeDto, with the same rules as YearQuarterRange.UnmarshalJSON.
// A JSON null leaves the YearQuarterRangeDto unchanged.
func (this *YearQuarterRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model YearQuarterRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = YearQuarterRangeDto(model)
	return nil
}

// ToModel returns the validated YearQuarterRange for this YearQuarterRangeDto.
func (this YearQuarterRangeDto) ToModel() (YearQuarterRange, error) {
	model := YearQuarterRange(this)

	if err := model.Validate(); err != nil {
		return YearQuarterRange{}, err
	}

	return model, nil
}

// ToDto returns the YearQuarterRangeDto for this YearQuarterRange.
func (this YearQuarterRange) ToDto() YearQuarterRangeDto {
	return YearQuarterRangeDto(this)
}
