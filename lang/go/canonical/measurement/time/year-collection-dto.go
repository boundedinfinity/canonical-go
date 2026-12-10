package time

// Source of truth: canonical-entities/docs/measurement/time/year-collection.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// YearCollectionDto is the data transfer object for YearCollection. The
// collection refers to no other entity, so the DTO has the same fields, and
// its Validate reuses the model's.
type YearCollectionDto struct {
	Id    id.ID  `json:"id"`
	Years []Year `json:"years"`
}

// Validate applies the YearCollection rules.
func (this YearCollectionDto) Validate() error {
	return YearCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this YearCollectionDto) MarshalJSON() ([]byte, error) {
	type alias YearCollectionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *YearCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearCollectionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidYearCollectionFn("%w", err)
	}

	dto := YearCollectionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated YearCollection for this DTO.
func (this YearCollectionDto) ToModel() (YearCollection, error) {
	collection := YearCollection(this)

	if err := collection.Validate(); err != nil {
		return YearCollection{}, err
	}

	return collection, nil
}

// ToDto returns the YearCollectionDto for this collection.
func (this YearCollection) ToDto() YearCollectionDto {
	return YearCollectionDto(this)
}
