package isoiec5218

// Source of truth: canonical-entities/docs/specifications/iso/iso-iec-5218.md,
// canonical-entities/docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISOIEC5218Dto is the data transfer object for
// ISOIEC5218. The model refers to no other entity, so the DTO has
// the same fields and its Validate reuses the model's.
type ISOIEC5218Dto struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the ISOIEC5218 rules.
func (this ISOIEC5218Dto) Validate() error {
	return ISOIEC5218(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ISOIEC5218Dto) MarshalJSON() ([]byte, error) {
	type alias ISOIEC5218Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISOIEC5218Dto. The receiver is unchanged on error or JSON null.
func (this *ISOIEC5218Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISOIEC5218Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ISOIEC5218Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ISOIEC5218 for this
// ISOIEC5218Dto.
func (this ISOIEC5218Dto) ToModel() (ISOIEC5218, error) {
	gender := ISOIEC5218(this)

	if err := gender.Validate(); err != nil {
		return ISOIEC5218{}, err
	}

	return gender, nil
}

// ToDto returns the ISOIEC5218Dto for this
// ISOIEC5218.
func (this ISOIEC5218) ToDto() ISOIEC5218Dto {
	return ISOIEC5218Dto(this)
}
