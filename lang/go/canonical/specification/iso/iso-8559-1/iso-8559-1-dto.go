package iso_8559_1

// Source of truth: canonical-entities/docs/specifications/iso/iso-8559-1.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISO85591Dto is the data transfer object for ISO85591. It refers to no other
// entity, so the DTO has the same fields and reuses the model's Validate.
type ISO85591Dto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the ISO85591 rules.
func (this ISO85591Dto) Validate() error {
	return ISO85591(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ISO85591Dto) MarshalJSON() ([]byte, error) {
	type alias ISO85591Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO85591Dto. The receiver is unchanged on error or JSON null.
func (this *ISO85591Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO85591Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ISO85591Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ISO85591 for this ISO85591Dto.
func (this ISO85591Dto) ToModel() (ISO85591, error) {
	measurement := ISO85591(this)

	if err := measurement.Validate(); err != nil {
		return ISO85591{}, err
	}

	return measurement, nil
}

// ToDto returns the ISO85591Dto for this ISO85591.
func (this ISO85591) ToDto() ISO85591Dto {
	return ISO85591Dto(this)
}
