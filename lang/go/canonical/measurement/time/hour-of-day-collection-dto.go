package time

// Source of truth: canonical-entities/docs/measurement/time/hour-of-day-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// HourOfDayCollectionDto is the data transfer object for
// HourOfDayCollection. The collection refers to no other entity, so the DTO
// has the same fields, and its Validate reuses the model's.
type HourOfDayCollectionDto struct {
	Id    id.ID       `json:"id"`
	Hours []HourOfDay `json:"hours"`
}

// Validate applies the HourOfDayCollection rules.
func (this HourOfDayCollectionDto) Validate() error {
	return HourOfDayCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayCollectionDto) MarshalJSON() ([]byte, error) {
	type alias HourOfDayCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HourOfDayCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDayCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHourOfDayCollectionFn("%w", err)
	}

	dto := HourOfDayCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated HourOfDayCollection for this DTO.
func (this HourOfDayCollectionDto) ToModel() (HourOfDayCollection, error) {
	collection := HourOfDayCollection(this)

	if err := collection.Validate(); err != nil {
		return HourOfDayCollection{}, err
	}

	return collection, nil
}

// ToDto returns the HourOfDayCollectionDto for this collection.
func (this HourOfDayCollection) ToDto() HourOfDayCollectionDto {
	return HourOfDayCollectionDto(this)
}
