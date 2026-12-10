package time

// Source of truth: canonical-entities/docs/measurement/time/year-quarter-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// YearQuarterCollectionDto is the data transfer object for
// YearQuarterCollection. The collection refers to no other entity, so the DTO
// has the same fields, and its Validate reuses the model's.
type YearQuarterCollectionDto struct {
	Id           id.ID         `json:"id"`
	YearQuarters []YearQuarter `json:"year-quarters"`
}

// Validate applies the YearQuarterCollection rules.
func (this YearQuarterCollectionDto) Validate() error {
	return YearQuarterCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterCollectionDto) MarshalJSON() ([]byte, error) {
	type alias YearQuarterCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *YearQuarterCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearQuarterCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidYearQuarterCollectionFn("%w", err)
	}

	dto := YearQuarterCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated YearQuarterCollection for this DTO.
func (this YearQuarterCollectionDto) ToModel() (YearQuarterCollection, error) {
	collection := YearQuarterCollection(this)

	if err := collection.Validate(); err != nil {
		return YearQuarterCollection{}, err
	}

	return collection, nil
}

// ToDto returns the YearQuarterCollectionDto for this collection.
func (this YearQuarterCollection) ToDto() YearQuarterCollectionDto {
	return YearQuarterCollectionDto(this)
}
