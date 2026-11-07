package time

// Source of truth: domain-model/measurement/time/year-quarter-collection.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// YearQuarterCollectionDto is the data transfer object for
// YearQuarterCollection. YearQuarterCollection holds no other Entities, so
// YearQuarterCollectionDto has the same fields.
type YearQuarterCollectionDto struct {
	Id           id.ID         `json:"id"`
	YearQuarters []YearQuarter `json:"year-quarters"`
}

// Validate applies the YearQuarterCollection rules; see
// YearQuarterCollection.Validate.
func (this YearQuarterCollectionDto) Validate() error {
	return YearQuarterCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterCollectionDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(YearQuarterCollection(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearQuarterCollectionDto, with the same rules as
// YearQuarterCollection.UnmarshalJSON. A JSON null leaves the
// YearQuarterCollectionDto unchanged.
func (this *YearQuarterCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model YearQuarterCollection

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = YearQuarterCollectionDto(model)
	return nil
}

// ToModel returns the validated YearQuarterCollection for this
// YearQuarterCollectionDto.
func (this YearQuarterCollectionDto) ToModel() (YearQuarterCollection, error) {
	model := YearQuarterCollection(this)

	if err := model.Validate(); err != nil {
		return YearQuarterCollection{}, err
	}

	return model, nil
}

// ToDto returns the YearQuarterCollectionDto for this YearQuarterCollection.
func (this YearQuarterCollection) ToDto() YearQuarterCollectionDto {
	return YearQuarterCollectionDto(this)
}
