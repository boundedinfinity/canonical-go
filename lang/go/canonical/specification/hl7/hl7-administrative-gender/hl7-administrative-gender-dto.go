package hl7administrativegender

// Source of truth: canonical-entities/docs/specifications/hl7/hl7-administrative-gender.md,
// canonical-entities/docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// HL7AdministrativeGenderDto is the data transfer object for
// HL7AdministrativeGender. The model refers to no other entity, so the DTO has
// the same fields and its Validate reuses the model's.
type HL7AdministrativeGenderDto struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the HL7AdministrativeGender rules.
func (this HL7AdministrativeGenderDto) Validate() error {
	return HL7AdministrativeGender(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HL7AdministrativeGenderDto) MarshalJSON() ([]byte, error) {
	type alias HL7AdministrativeGenderDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HL7AdministrativeGenderDto. The receiver is unchanged on error or JSON null.
func (this *HL7AdministrativeGenderDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HL7AdministrativeGenderDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := HL7AdministrativeGenderDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated HL7AdministrativeGender for this
// HL7AdministrativeGenderDto.
func (this HL7AdministrativeGenderDto) ToModel() (HL7AdministrativeGender, error) {
	gender := HL7AdministrativeGender(this)

	if err := gender.Validate(); err != nil {
		return HL7AdministrativeGender{}, err
	}

	return gender, nil
}

// ToDto returns the HL7AdministrativeGenderDto for this
// HL7AdministrativeGender.
func (this HL7AdministrativeGender) ToDto() HL7AdministrativeGenderDto {
	return HL7AdministrativeGenderDto(this)
}
