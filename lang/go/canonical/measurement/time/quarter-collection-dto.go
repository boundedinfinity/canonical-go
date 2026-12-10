package time

// Source of truth: canonical-entities/docs/measurement/time/quarter-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// QuarterCollectionDto is the data transfer object for QuarterCollection. The
// collection refers to no other entity, so the DTO has the same fields, and
// its Validate reuses the model's.
type QuarterCollectionDto struct {
	Id       id.ID     `json:"id"`
	Quarters []Quarter `json:"quarters"`
}

// Validate applies the QuarterCollection rules.
func (this QuarterCollectionDto) Validate() error {
	return QuarterCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this QuarterCollectionDto) MarshalJSON() ([]byte, error) {
	type alias QuarterCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *QuarterCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias QuarterCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidQuarterCollectionFn("%w", err)
	}

	dto := QuarterCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated QuarterCollection for this DTO.
func (this QuarterCollectionDto) ToModel() (QuarterCollection, error) {
	collection := QuarterCollection(this)

	if err := collection.Validate(); err != nil {
		return QuarterCollection{}, err
	}

	return collection, nil
}

// ToDto returns the QuarterCollectionDto for this collection.
func (this QuarterCollection) ToDto() QuarterCollectionDto {
	return QuarterCollectionDto(this)
}
