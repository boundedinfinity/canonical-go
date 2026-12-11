// Package omb_spd_15 implements the OMBSPD15 data type.
//
// Source of truth: canonical-entities/docs/specifications/omb/omb-spd-15.md
package omb_spd_15

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ombSPD15NameValidation = validation.String[string]("name").OneOf(
		"American Indian or Alaska Native",
		"Asian",
		"Black or African American",
		"Hispanic or Latino",
		"Middle Eastern or North African",
		"Native Hawaiian or Pacific Islander",
		"White",
	)
	ombSPD15DefinitionValidation = validation.String[string]("definition").Min(1).Max(500)

	// ErrInvalidOMBSPD15 is wrapped by every OMBSPD15 validation error.
	ErrInvalidOMBSPD15 = errorer.New("invalid omb spd 15")
	ErrId              = id.ErrInvalid
	ErrName            = errorer.New("name")
	ErrDefinition      = errorer.New("definition")

	errOMBSPD15IdFn         = errorer.Func(ErrInvalidOMBSPD15, ErrId)
	errOMBSPD15NameFn       = errorer.Func(ErrInvalidOMBSPD15, ErrName)
	errOMBSPD15DefinitionFn = errorer.Func(ErrInvalidOMBSPD15, ErrDefinition)
)

// OMBSPD15 is one of the seven minimum race and ethnicity categories in the
// US Office of Management and Budget's Statistical Policy Directive No. 15, as
// revised in 2024, with its definition.
type OMBSPD15 struct {
	Id         id.ID  `json:"id"`
	Name       string `json:"name"`
	Definition string `json:"definition"`
}

// Validate checks every field and returns all failures together. Each failure
// wraps ErrOMBSPD15 and the field's sentinel (ErrName, etc.). Definition must
// equal the definition of the entry with this Name in omb-spd-15.json, so a
// category outside that file fails validation.
func (this OMBSPD15) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errOMBSPD15IdFn("%w", err))
	}

	if err := ombSPD15NameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errOMBSPD15NameFn("%w", err))
	} else if definition, ok := ombSPD15Definitions[this.Name]; !ok {
		errs = append(errs, errOMBSPD15NameFn("%q is not in omb-spd-15.json", this.Name))
	} else if this.Definition != definition {
		errs = append(errs, errOMBSPD15DefinitionFn("%q does not equal the omb-spd-15.json definition", this.Definition))
	}

	if err := ombSPD15DefinitionValidation.Validate(this.Definition); err != nil {
		errs = append(errs, errOMBSPD15DefinitionFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this OMBSPD15) MarshalJSON() ([]byte, error) {
	type alias OMBSPD15
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// OMBSPD15. The receiver is unchanged on error or JSON null.
func (this *OMBSPD15) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias OMBSPD15
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	category := OMBSPD15(decoded)

	if err := category.Validate(); err != nil {
		return err
	}

	*this = category
	return nil
}

// NewOMBSPD15 returns a validated OMBSPD15 with a new ID. Name must be one of
// the seven categories and Definition must match omb-spd-15.json.
func NewOMBSPD15(name, definition string) (OMBSPD15, error) {
	category := OMBSPD15{
		Id:         id.Random(),
		Name:       name,
		Definition: definition,
	}

	if err := category.Validate(); err != nil {
		return OMBSPD15{}, err
	}

	return category, nil
}

// MustNewOMBSPD15 is like NewOMBSPD15 but panics if the category is invalid.
func MustNewOMBSPD15(name, definition string) OMBSPD15 {
	category, err := NewOMBSPD15(name, definition)

	if err != nil {
		panic(err)
	}

	return category
}
