package person

// Source of truth: canonical-entities/docs/person/sex.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	sexNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidSex is wrapped by every Sex validation error.
	ErrInvalidSex = errorer.New("invalid sex")

	// The field sentinels are shared within the package.
	ErrName                    = errorer.New("name")
	ErrDescription             = errorer.New("description")
	ErrRequired                = errorer.New("required")
	ErrISOIEC5218              = errorer.New("iso-iec-5218")
	ErrHL7AdministrativeGender = errorer.New("hl7-administrative-gender")

	errSexIdFn          = errorer.Func(ErrInvalidSex, id.ErrInvalid)
	errSexNameFn        = errorer.Func(ErrInvalidSex, ErrName)
	errSexDescriptionFn = errorer.Func(ErrInvalidSex, ErrDescription)
	errSexRequiredFn    = errorer.Func(ErrInvalidSex, ErrRequired)
	errSexISOIEC5218Fn  = errorer.Func(ErrInvalidSex, ErrISOIEC5218)
	errSexHL7Fn         = errorer.Func(ErrInvalidSex, ErrHL7AdministrativeGender)
)

// Sex is a person's sex, as recorded on documents and in records, independent
// of any one coding standard. It links to the entry for it in each standard
// that has one. The linked records are not owned.
type Sex struct {
	Id                      id.ID                                                              `json:"id"`
	Name                    optioner.Option[string]                                            `json:"name,omitzero"`
	Description             optioner.Option[description.Description]                           `json:"description,omitzero"`
	ISOIEC5218              optioner.Option[iso_iec_5218.ISOIEC5218]                           `json:"iso-iec-5218,omitzero"`
	HL7AdministrativeGender optioner.Option[hl7_administrative_gender.HL7AdministrativeGender] `json:"hl7-administrative-gender,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidSex and the field's sentinel. At least one field must
// be present. Lengths are counted in characters (runes), not bytes.
func (this Sex) Validate() error {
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
func (this Sex) MarshalJSON() ([]byte, error) {
	type alias Sex
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Sex. The
// receiver is unchanged on error or JSON null.
func (this *Sex) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Sex
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	sex := Sex(decoded)

	if err := sex.Validate(); err != nil {
		return err
	}

	*this = sex
	return nil
}

// New returns a validated Sex with a new ID. Pass optioner.None for any part
// that is not present.
func NewSex(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	iso optioner.Option[iso_iec_5218.ISOIEC5218],
	gender optioner.Option[hl7_administrative_gender.HL7AdministrativeGender],
) (Sex, error) {
	sex := Sex{
		Id:                      id.Random(),
		Name:                    name,
		Description:             desc,
		ISOIEC5218:              iso,
		HL7AdministrativeGender: gender,
	}

	if err := sex.Validate(); err != nil {
		return Sex{}, err
	}

	return sex, nil
}

// MustNew is like New but panics if the Sex is invalid.
func MustNewSex(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	iso optioner.Option[iso_iec_5218.ISOIEC5218],
	gender optioner.Option[hl7_administrative_gender.HL7AdministrativeGender],
) Sex {
	sex, err := NewSex(name, desc, iso, gender)

	if err != nil {
		panic(err)
	}

	return sex
}
