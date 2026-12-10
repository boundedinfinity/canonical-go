package appliance

// Source of truth: canonical-entities/docs/appliance/appliance.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ApplianceDto is the data transfer object for Appliance. Appliance refers to
// no other entity, so the DTO has the same fields and reuses the model's
// Validate.
type ApplianceDto struct {
	Id    id.ID                   `json:"id"`
	Name  string                  `json:"name"`
	Model optioner.Option[string] `json:"model,omitzero"`
}

// Validate applies the Appliance rules.
func (this ApplianceDto) Validate() error {
	return Appliance(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ApplianceDto) MarshalJSON() ([]byte, error) {
	type alias ApplianceDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ApplianceDto.
func (this *ApplianceDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ApplianceDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ApplianceDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated Appliance for this ApplianceDto.
func (this ApplianceDto) ToModel() (Appliance, error) {
	appliance := Appliance(this)

	if err := appliance.Validate(); err != nil {
		return Appliance{}, err
	}

	return appliance, nil
}

// ToDto returns the ApplianceDto for this Appliance.
func (this Appliance) ToDto() ApplianceDto {
	return ApplianceDto(this)
}
