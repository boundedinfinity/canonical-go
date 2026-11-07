package time

// Source of truth: domain-model/measurement/time/year-collection.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// YearCollectionDto is the data transfer object for YearCollection.
// YearCollection holds no other Entities, so YearCollectionDto has the same
// fields.
type YearCollectionDto struct {
	Id    id.ID  `json:"id"`
	Years []Year `json:"years"`
}

// Validate applies the YearCollection rules; see YearCollection.Validate.
func (this YearCollectionDto) Validate() error {
	return YearCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this YearCollectionDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(YearCollection(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearCollectionDto, with the same rules as YearCollection.UnmarshalJSON.
// A JSON null leaves the YearCollectionDto unchanged.
func (this *YearCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model YearCollection

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = YearCollectionDto(model)
	return nil
}

// ToModel returns the validated YearCollection for this YearCollectionDto.
func (this YearCollectionDto) ToModel() (YearCollection, error) {
	model := YearCollection(this)

	if err := model.Validate(); err != nil {
		return YearCollection{}, err
	}

	return model, nil
}

// ToDto returns the YearCollectionDto for this YearCollection.
func (this YearCollection) ToDto() YearCollectionDto {
	return YearCollectionDto(this)
}
