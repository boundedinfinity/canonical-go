package time

// Source of truth: domain-model/measurement/time/quarter-collection.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
)

// QuarterCollectionDto is the data transfer object for QuarterCollection.
// QuarterCollection holds no other Entities, so QuarterCollectionDto has the
// same fields.
type QuarterCollectionDto struct {
	Id       id.ID     `json:"id"`
	Quarters []Quarter `json:"quarters"`
}

// Validate applies the QuarterCollection rules; see QuarterCollection.Validate.
func (this QuarterCollectionDto) Validate() error {
	return QuarterCollection(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this QuarterCollectionDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(QuarterCollection(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// QuarterCollectionDto, with the same rules as QuarterCollection.UnmarshalJSON.
// A JSON null leaves the QuarterCollectionDto unchanged.
func (this *QuarterCollectionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var model QuarterCollection

	if err := json.Unmarshal(data, &model); err != nil {
		return err
	}

	*this = QuarterCollectionDto(model)
	return nil
}

// ToModel returns the validated QuarterCollection for this
// QuarterCollectionDto.
func (this QuarterCollectionDto) ToModel() (QuarterCollection, error) {
	model := QuarterCollection(this)

	if err := model.Validate(); err != nil {
		return QuarterCollection{}, err
	}

	return model, nil
}

// ToDto returns the QuarterCollectionDto for this QuarterCollection.
func (this QuarterCollection) ToDto() QuarterCollectionDto {
	return QuarterCollectionDto(this)
}
