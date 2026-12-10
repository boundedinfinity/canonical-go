package time

// Source of truth: canonical-entities/docs/measurement/time/month-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// MonthCollectionDto is the data transfer object for MonthCollection. The
// collection refers to no other entity, so the DTO has the same fields, and
// its Validate reuses the model's.
type MonthCollectionDto struct {
	Id     id.ID   `json:"id"`
	Months []Month `json:"months"`
}

// Validate applies the MonthCollection rules.
func (this MonthCollectionDto) Validate() error {
	return MonthCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this MonthCollectionDto) MarshalJSON() ([]byte, error) {
	type alias MonthCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *MonthCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MonthCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidMonthCollectionFn("%w", err)
	}

	dto := MonthCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated MonthCollection for this DTO.
func (this MonthCollectionDto) ToModel() (MonthCollection, error) {
	collection := MonthCollection(this)

	if err := collection.Validate(); err != nil {
		return MonthCollection{}, err
	}

	return collection, nil
}

// ToDto returns the MonthCollectionDto for this collection.
func (this MonthCollection) ToDto() MonthCollectionDto {
	return MonthCollectionDto(this)
}
