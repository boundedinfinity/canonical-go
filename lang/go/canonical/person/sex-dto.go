package person

// Source of truth: canonical-entities/docs/person/sex.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SexDto is the data transfer object for Sex. ISOIEC5218 and
// HL7AdministrativeGender hold the IDs of the standard entries instead of the
// entries.
type SexDto struct {
	Id                      id.ID                                    `json:"id"`
	Name                    optioner.Option[string]                  `json:"name,omitzero"`
	Description             optioner.Option[description.Description] `json:"description,omitzero"`
	ISOIEC5218              optioner.Option[id.ID]                   `json:"iso-iec-5218,omitzero"`
	HL7AdministrativeGender optioner.Option[id.ID]                   `json:"hl7-administrative-gender,omitzero"`
}

// Validate applies the Sex rules, with the standard entries checked as IDs.
func (this SexDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errSexIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.ISOIEC5218.Empty() && this.HL7AdministrativeGender.Empty() {
		errs = append(errs, errSexRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := sexNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errSexNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errSexDescriptionFn("%w", err))
		}
	}

	if this.ISOIEC5218.Defined() {
		if err := this.ISOIEC5218.Get().Validate(); err != nil {
			errs = append(errs, errSexISOIEC5218Fn("%w", err))
		}
	}

	if this.HL7AdministrativeGender.Defined() {
		if err := this.HL7AdministrativeGender.Get().Validate(); err != nil {
			errs = append(errs, errSexHL7Fn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this SexDto) MarshalJSON() ([]byte, error) {
	type alias SexDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded SexDto.
// The receiver is unchanged on error or JSON null.
func (this *SexDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias SexDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := SexDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves ISOIEC5218 and HL7AdministrativeGender and returns the
// validated Sex. Every resolution failure wraps resolve.ErrResolve. A
// resolver is only called when its field is present, so it may be nil
// otherwise.
func (this SexDto) ToModel(
	isoCodes resolve.Resolver[id.ID, iso_iec_5218.ISOIEC5218],
	genders resolve.Resolver[id.ID, hl7_administrative_gender.HL7AdministrativeGender],
) (Sex, error) {
	if err := this.Validate(); err != nil {
		return Sex{}, err
	}

	var errs []error

	isoEntry, err := resolve.Option(isoCodes, this.ISOIEC5218)

	if err != nil {
		errs = append(errs, fmt.Errorf("iso-iec-5218 %w", err))
	}

	genderEntry, err := resolve.Option(genders, this.HL7AdministrativeGender)

	if err != nil {
		errs = append(errs, fmt.Errorf("hl7-administrative-gender %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Sex{}, err
	}

	sex := Sex{
		Id:                      this.Id,
		Name:                    this.Name,
		Description:             this.Description,
		ISOIEC5218:              isoEntry,
		HL7AdministrativeGender: genderEntry,
	}

	if err := sex.Validate(); err != nil {
		return Sex{}, err
	}

	return sex, nil
}

// ToDto returns the SexDto for this Sex.
func (this Sex) ToDto() SexDto {
	return SexDto{
		Id:                      this.Id,
		Name:                    this.Name,
		Description:             this.Description,
		ISOIEC5218:              optioner.Map(this.ISOIEC5218, func(entry iso_iec_5218.ISOIEC5218) id.ID { return entry.Id }),
		HL7AdministrativeGender: optioner.Map(this.HL7AdministrativeGender, func(entry hl7_administrative_gender.HL7AdministrativeGender) id.ID { return entry.Id }),
	}
}
