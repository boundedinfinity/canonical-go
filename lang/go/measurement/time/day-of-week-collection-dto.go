package time

// Source of truth: domain-model/measurement/time/day-of-week-collection.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// DayOfWeekCollectionDto is the data transfer object for DayOfWeekCollection.
// DayOfWeekCollection holds no other Entities, so DayOfWeekCollectionDto has
// the same fields.
type DayOfWeekCollectionDto struct {
	Id   id.ID       `json:"id"`
	Days []DayOfWeek `json:"days"`
}

// Validate applies the DayOfWeekCollection rules; see
// DayOfWeekCollection.Validate.
func (this DayOfWeekCollectionDto) Validate() error {
	return DayOfWeekCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DayOfWeekCollectionDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(DayOfWeekCollection(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DayOfWeekCollectionDto, with the same rules as
// DayOfWeekCollection.UnmarshalJSON. A JSON null leaves the
// DayOfWeekCollectionDto unchanged.
func (this *DayOfWeekCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model DayOfWeekCollection

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = DayOfWeekCollectionDto(model)
	return nil
}

// ToModel returns the validated DayOfWeekCollection for this
// DayOfWeekCollectionDto.
func (this DayOfWeekCollectionDto) ToModel() (DayOfWeekCollection, error) {
	model := DayOfWeekCollection(this)

	if err := model.Validate(); err != nil {
		return DayOfWeekCollection{}, err
	}

	return model, nil
}

// ToDto returns the DayOfWeekCollectionDto for this DayOfWeekCollection.
func (this DayOfWeekCollection) ToDto() DayOfWeekCollectionDto {
	return DayOfWeekCollectionDto(this)
}
