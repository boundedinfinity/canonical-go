// Package cdc_race_and_ethnicity implements the CDCRaceAndEthnicity data type.
//
// Source of truth: canonical-entities/docs/specifications/cdc/cdc-race-and-ethnicity.md
package cdc_race_and_ethnicity

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	cdcCodeValidation       = validation.String[string]("code").Match(regexp.MustCompile(`^[0-9]{4}-[0-9]$`))
	cdcNameValidation       = validation.String[string]("name").Min(1).Max(100)
	cdcParentCodeValidation = validation.String[string]("parent-code").Match(regexp.MustCompile(`^[0-9]{4}-[0-9]$`))

	// ErrInvalidCDCRaceAndEthnicity is wrapped by every CDCRaceAndEthnicity
	// validation error.
	ErrInvalidCDCRaceAndEthnicity = errorer.New("invalid cdc race and ethnicity")
	ErrId                         = id.ErrInvalid
	ErrCode                       = errorer.New("code")
	ErrName                       = errorer.New("name")
	ErrParentCode                 = errorer.New("parent-code")

	errCDCIdFn         = errorer.Func(ErrInvalidCDCRaceAndEthnicity, ErrId)
	errCDCCodeFn       = errorer.Func(ErrInvalidCDCRaceAndEthnicity, ErrCode)
	errCDCNameFn       = errorer.Func(ErrInvalidCDCRaceAndEthnicity, ErrName)
	errCDCParentCodeFn = errorer.Func(ErrInvalidCDCRaceAndEthnicity, ErrParentCode)
)

// CDCRaceAndEthnicity is one ethnicity code from the CDC Race and Ethnicity
// code set, such as 2135-2 (Hispanic or Latino) or 2148-5 (Mexican), with its
// name and the broader code it falls under.
type CDCRaceAndEthnicity struct {
	Id         id.ID                   `json:"id"`
	Code       string                  `json:"code"`
	Name       string                  `json:"name"`
	ParentCode optioner.Option[string] `json:"parent-code,omitzero"`
}

// Validate checks every field and returns all failures together. Each failure
// wraps ErrInvalidCDCRaceAndEthnicity and the field's sentinel (ErrCode, etc.).
// Code must be one of the codes in cdc-race-and-ethnicity.json, and Name and
// ParentCode must equal that entry's name and parent, so a code outside the
// file fails validation.
func (this CDCRaceAndEthnicity) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errCDCIdFn("%w", err))
	}

	if err := cdcCodeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCDCCodeFn("%w", err))
	} else if _, ok := cdcEntries[this.Code]; !ok {
		errs = append(errs, errCDCCodeFn("%q is not in cdc-race-and-ethnicity.json", this.Code))
	}

	if err := cdcNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errCDCNameFn("%w", err))
	} else if entry, ok := cdcEntries[this.Code]; ok && this.Name != entry.Name {
		errs = append(errs, errCDCNameFn("%q does not equal the cdc-race-and-ethnicity.json name %q", this.Name, entry.Name))
	}

	if this.ParentCode.Defined() {
		if err := cdcParentCodeValidation.Validate(this.ParentCode.Get()); err != nil {
			errs = append(errs, errCDCParentCodeFn("%w", err))
		} else if entry, ok := cdcEntries[this.Code]; ok {
			if !entry.Parent.Defined() {
				errs = append(errs, errCDCParentCodeFn("%q is set, but the cdc-race-and-ethnicity.json entry has no parent", this.ParentCode.Get()))
			} else if this.ParentCode.Get() != entry.Parent.Get() {
				errs = append(errs, errCDCParentCodeFn("%q does not equal the cdc-race-and-ethnicity.json parent %q", this.ParentCode.Get(), entry.Parent.Get()))
			}
		}
	} else if entry, ok := cdcEntries[this.Code]; ok && entry.Parent.Defined() {
		errs = append(errs, errCDCParentCodeFn("missing, but the cdc-race-and-ethnicity.json entry has parent %q", entry.Parent.Get()))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CDCRaceAndEthnicity) MarshalJSON() ([]byte, error) {
	type alias CDCRaceAndEthnicity
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CDCRaceAndEthnicity. The receiver is unchanged on error or JSON null.
func (this *CDCRaceAndEthnicity) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CDCRaceAndEthnicity
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	code := CDCRaceAndEthnicity(decoded)

	if err := code.Validate(); err != nil {
		return err
	}

	*this = code
	return nil
}

// NewCDCRaceAndEthnicity returns a validated CDCRaceAndEthnicity with a new ID.
// An empty parentCode is treated as not present.
func NewCDCRaceAndEthnicity(code, name, parentCode string) (CDCRaceAndEthnicity, error) {
	race := CDCRaceAndEthnicity{
		Id:         id.Random(),
		Code:       code,
		Name:       name,
		ParentCode: optioner.OfZero(parentCode),
	}

	if err := race.Validate(); err != nil {
		return CDCRaceAndEthnicity{}, err
	}

	return race, nil
}

// MustNewCDCRaceAndEthnicity is like NewCDCRaceAndEthnicity but panics if the
// code is invalid.
func MustNewCDCRaceAndEthnicity(code, name, parentCode string) CDCRaceAndEthnicity {
	race, err := NewCDCRaceAndEthnicity(code, name, parentCode)

	if err != nil {
		panic(err)
	}

	return race
}
