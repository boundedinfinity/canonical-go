package time

// Source of truth: domain-model/measurement/time/hour-of-day-collection.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// HourOfDayCollectionDto is the data transfer object for HourOfDayCollection.
// HourOfDayCollection holds no other Entities, so HourOfDayCollectionDto has
// the same fields.
type HourOfDayCollectionDto struct {
	Id    id.ID       `json:"id"`
	Hours []HourOfDay `json:"hours"`
}

// Validate applies the HourOfDayCollection rules; see
// HourOfDayCollection.Validate.
func (this HourOfDayCollectionDto) Validate() error {
	return HourOfDayCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayCollectionDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(HourOfDayCollection(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HourOfDayCollectionDto, with the same rules as
// HourOfDayCollection.UnmarshalJSON. A JSON null leaves the
// HourOfDayCollectionDto unchanged.
func (this *HourOfDayCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model HourOfDayCollection

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = HourOfDayCollectionDto(model)
	return nil
}

// ToModel returns the validated HourOfDayCollection for this
// HourOfDayCollectionDto.
func (this HourOfDayCollectionDto) ToModel() (HourOfDayCollection, error) {
	model := HourOfDayCollection(this)

	if err := model.Validate(); err != nil {
		return HourOfDayCollection{}, err
	}

	return model, nil
}

// ToDto returns the HourOfDayCollectionDto for this HourOfDayCollection.
func (this HourOfDayCollection) ToDto() HourOfDayCollectionDto {
	return HourOfDayCollectionDto(this)
}
