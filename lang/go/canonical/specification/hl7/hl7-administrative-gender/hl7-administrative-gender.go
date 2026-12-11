// Package hl7_administrative_gender implements the HL7AdministrativeGender data
// type.
//
// Source of truth: canonical-entities/docs/specifications/hl7/hl7-administrative-gender.md
package hl7_administrative_gender

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	hl7AdministrativeGenderCodeValidation = validation.String[string]("code").OneOf("male", "female", "other", "unknown")
	hl7AdministrativeGenderNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidHL7AdministrativeGender is wrapped by every
	// HL7AdministrativeGender validation error.
	ErrInvalidHL7AdministrativeGender = errorer.New("invalid hl7 administrative gender")

	// Field sentinels shared by the model and its DTO.
	ErrId          = id.ErrInvalid
	ErrCode        = errorer.New("code")
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errHL7AdministrativeGenderIdFn          = errorer.Func(ErrInvalidHL7AdministrativeGender, ErrId)
	errHL7AdministrativeGenderCodeFn        = errorer.Func(ErrInvalidHL7AdministrativeGender, ErrCode)
	errHL7AdministrativeGenderNameFn        = errorer.Func(ErrInvalidHL7AdministrativeGender, ErrName)
	errHL7AdministrativeGenderDescriptionFn = errorer.Func(ErrInvalidHL7AdministrativeGender, ErrDescription)
)

// HL7AdministrativeGender is a code from the HL7 FHIR AdministrativeGender
// value set, the gender a person or animal is recorded with for administrative
// purposes. Name must be the English name that
// hl7-administrative-gender.json gives for Code.
type HL7AdministrativeGender struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidHL7AdministrativeGender and the field's sentinel
// (ErrCode, ErrName, ...). Code must be one of the file's codes, and Name must
// equal the name the file gives for that code.
func (this HL7AdministrativeGender) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHL7AdministrativeGenderIdFn("%w", err))
	}

	if err := hl7AdministrativeGenderCodeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errHL7AdministrativeGenderCodeFn("%w", err))
	} else if entry, ok := hl7AdministrativeGenderByCode[this.Code]; !ok {
		errs = append(errs, errHL7AdministrativeGenderCodeFn("%q is not a code in hl7-administrative-gender.json", this.Code))
	} else if entry.Name != this.Name {
		errs = append(errs, errHL7AdministrativeGenderNameFn("%q: must be %q, the name of %q in hl7-administrative-gender.json", this.Name, entry.Name, this.Code))
	}

	if err := hl7AdministrativeGenderNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errHL7AdministrativeGenderNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errHL7AdministrativeGenderDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this HL7AdministrativeGender) MarshalJSON() ([]byte, error) {
	type alias HL7AdministrativeGender
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HL7AdministrativeGender. The receiver is unchanged on error or JSON null.
func (this *HL7AdministrativeGender) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HL7AdministrativeGender
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	gender := HL7AdministrativeGender(decoded)

	if err := gender.Validate(); err != nil {
		return err
	}

	*this = gender
	return nil
}

// NewHL7AdministrativeGender returns a validated HL7AdministrativeGender with a
// new ID. The description is trimmed, and an empty one is treated as not
// present.
func NewHL7AdministrativeGender(code, name, desc string) (HL7AdministrativeGender, error) {
	gender := HL7AdministrativeGender{
		Id:          id.Random(),
		Code:        code,
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := gender.Validate(); err != nil {
		return HL7AdministrativeGender{}, err
	}

	return gender, nil
}

// MustNewHL7AdministrativeGender is like NewHL7AdministrativeGender but panics
// if the HL7AdministrativeGender is invalid.
func MustNewHL7AdministrativeGender(code, name, desc string) HL7AdministrativeGender {
	gender, err := NewHL7AdministrativeGender(code, name, desc)

	if err != nil {
		panic(err)
	}

	return gender
}
