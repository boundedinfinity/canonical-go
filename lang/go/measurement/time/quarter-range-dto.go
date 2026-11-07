package time

// Source of truth: domain-model/measurement/time/quarter-range.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// QuarterRangeDto is the data transfer object for QuarterRange. QuarterRange
// holds no other Entities, so QuarterRangeDto has the same fields.
type QuarterRangeDto struct {
	Id    id.ID   `json:"id"`
	Start Quarter `json:"start"`
	End   Quarter `json:"end"`
}

// Validate applies the QuarterRange rules; see QuarterRange.Validate.
func (this QuarterRangeDto) Validate() error {
	return QuarterRange(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this QuarterRangeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(QuarterRange(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// QuarterRangeDto, with the same rules as QuarterRange.UnmarshalJSON.
// A JSON null leaves the QuarterRangeDto unchanged.
func (this *QuarterRangeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model QuarterRange

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = QuarterRangeDto(model)
	return nil
}

// ToModel returns the validated QuarterRange for this QuarterRangeDto.
func (this QuarterRangeDto) ToModel() (QuarterRange, error) {
	model := QuarterRange(this)

	if err := model.Validate(); err != nil {
		return QuarterRange{}, err
	}

	return model, nil
}

// ToDto returns the QuarterRangeDto for this QuarterRange.
func (this QuarterRange) ToDto() QuarterRangeDto {
	return QuarterRangeDto(this)
}
