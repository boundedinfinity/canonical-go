package appliance

// Source of truth: canonical-entities/docs/appliance/appliance-part.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// AppliancePartDto is the data transfer object for AppliancePart. It refers to
// no other entity, so the DTO has the same fields and reuses the model's
// Validate.
type AppliancePartDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the AppliancePart rules.
func (this AppliancePartDto) Validate() error {
	return AppliancePart(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this AppliancePartDto) MarshalJSON() ([]byte, error) {
	type alias AppliancePartDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AppliancePartDto.
func (this *AppliancePartDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AppliancePartDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AppliancePartDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated AppliancePart for this AppliancePartDto.
func (this AppliancePartDto) ToModel() (AppliancePart, error) {
	part := AppliancePart(this)

	if err := part.Validate(); err != nil {
		return AppliancePart{}, err
	}

	return part, nil
}

// ToDto returns the AppliancePartDto for this AppliancePart.
func (this AppliancePart) ToDto() AppliancePartDto {
	return AppliancePartDto(this)
}
