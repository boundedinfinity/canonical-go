package cdc_race_and_ethnicity

// Source of truth: canonical-entities/docs/specifications/cdc/cdc-race-and-ethnicity.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CDCRaceAndEthnicityDto is the data transfer object for CDCRaceAndEthnicity.
// A CDCRaceAndEthnicity refers to no other entity, so the DTO has the same
// fields, and its Validate reuses the model's.
type CDCRaceAndEthnicityDto struct {
	Id         id.ID                   `json:"id"`
	Code       string                  `json:"code"`
	Name       string                  `json:"name"`
	ParentCode optioner.Option[string] `json:"parent-code,omitzero"`
}

// Validate applies the CDCRaceAndEthnicity rules.
func (this CDCRaceAndEthnicityDto) Validate() error {
	return CDCRaceAndEthnicity(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this CDCRaceAndEthnicityDto) MarshalJSON() ([]byte, error) {
	type alias CDCRaceAndEthnicityDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and unmarshals the DTO, checking
// its rules. The receiver is unchanged on error or JSON null.
func (this *CDCRaceAndEthnicityDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CDCRaceAndEthnicityDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CDCRaceAndEthnicityDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated CDCRaceAndEthnicity for this DTO.
func (this CDCRaceAndEthnicityDto) ToModel() (CDCRaceAndEthnicity, error) {
	race := CDCRaceAndEthnicity(this)

	if err := race.Validate(); err != nil {
		return CDCRaceAndEthnicity{}, err
	}

	return race, nil
}

// ToDto returns the CDCRaceAndEthnicityDto for this CDCRaceAndEthnicity.
func (this CDCRaceAndEthnicity) ToDto() CDCRaceAndEthnicityDto {
	return CDCRaceAndEthnicityDto(this)
}
