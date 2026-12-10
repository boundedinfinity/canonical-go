package time

// Source of truth: canonical-entities/docs/measurement/time/day-of-week-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// DayOfWeekCollectionDto is the data transfer object for
// DayOfWeekCollection. The collection refers to no other entity, so the DTO
// has the same fields, and its Validate reuses the model's.
type DayOfWeekCollectionDto struct {
	Id   id.ID       `json:"id"`
	Days []DayOfWeek `json:"days"`
}

// Validate applies the DayOfWeekCollection rules.
func (this DayOfWeekCollectionDto) Validate() error {
	return DayOfWeekCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DayOfWeekCollectionDto) MarshalJSON() ([]byte, error) {
	type alias DayOfWeekCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *DayOfWeekCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DayOfWeekCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidDayOfWeekCollectionFn("%w", err)
	}

	dto := DayOfWeekCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated DayOfWeekCollection for this DTO.
func (this DayOfWeekCollectionDto) ToModel() (DayOfWeekCollection, error) {
	collection := DayOfWeekCollection(this)

	if err := collection.Validate(); err != nil {
		return DayOfWeekCollection{}, err
	}

	return collection, nil
}

// ToDto returns the DayOfWeekCollectionDto for this collection.
func (this DayOfWeekCollection) ToDto() DayOfWeekCollectionDto {
	return DayOfWeekCollectionDto(this)
}
