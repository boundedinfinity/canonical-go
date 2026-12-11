// Package iso_3166_2 implements the ISO31662 data type, and the catalog of
// entries in iso-3166-2.json.
//
// Source of truth: canonical-entities/docs/specifications/iso/iso-3166-2.md
package iso_3166_2

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	codePattern    = regexp.MustCompile(`^[A-Z]{2}-[A-Z0-9]{1,3}$`)
	countryPattern = regexp.MustCompile(`^[A-Z]{2}$`)

	codeValidation          = validation.String[string]("code").Match(codePattern)
	countryValidation       = validation.String[string]("country").Match(countryPattern)
	nameValidation          = validation.String[string]("name").Min(1).Max(100)
	categoryValidation      = validation.String[string]("category").Min(1).Max(50)
	parentValidation        = validation.String[string]("parent").Match(codePattern)
	alternateCodeValidation = validation.String[string]("alternate-code").Min(1).Max(10)
	previousCodeValidation  = validation.String[string]("previous-code").Match(codePattern)

	// ErrInvalidISO31662 is wrapped by every ISO31662 validation error.
	ErrInvalidISO31662 = errorer.New("invalid iso 3166-2")
	// ErrId aliases id.ErrInvalid.
	ErrId = id.ErrInvalid
	// Field sentinels. Each failure wraps ErrInvalidISO31662 and one of these.
	ErrCode          = errorer.New("code")
	ErrCountry       = errorer.New("country")
	ErrName          = errorer.New("name")
	ErrCategory      = errorer.New("category")
	ErrParent        = errorer.New("parent")
	ErrAlternateCode = errorer.New("alternate-code")
	ErrPreviousCode  = errorer.New("previous-code")
	// Cross-field sentinels; the spec's # Validation section has one rule each.
	ErrCountryMismatch = errorer.New("code does not start with the country's alpha-2")
	ErrParentCountry   = errorer.New("parent belongs to a different country")
	ErrParentSelf      = errorer.New("parent is the subdivision itself")
	ErrParentCycle     = errorer.New("parent chain repeats a code")

	errIdFn            = errorer.Func(ErrInvalidISO31662, ErrId)
	errCodeFn          = errorer.Func(ErrInvalidISO31662, ErrCode)
	errCountryFn       = errorer.Func(ErrInvalidISO31662, ErrCountry)
	errNameFn          = errorer.Func(ErrInvalidISO31662, ErrName)
	errCategoryFn      = errorer.Func(ErrInvalidISO31662, ErrCategory)
	errParentFn        = errorer.Func(ErrInvalidISO31662, ErrParent)
	errAlternateCodeFn = errorer.Func(ErrInvalidISO31662, ErrAlternateCode)
	errPreviousCodeFn  = errorer.Func(ErrInvalidISO31662, ErrPreviousCode)

	errCountryMismatchFn = errorer.Func(ErrInvalidISO31662, ErrCountryMismatch)
	errParentCountryFn   = errorer.Func(ErrInvalidISO31662, ErrParentCountry)
	errParentSelfFn      = errorer.Func(ErrInvalidISO31662, ErrParentSelf)
	errParentCycleFn     = errorer.Func(ErrInvalidISO31662, ErrParentCycle)
)

// ISO31662 is one entry in ISO 3166-2: a principal subdivision of the country
// in ISO 3166-1, such as a state, province, or region.
type ISO31662 struct {
	Id            id.ID                     `json:"id"`
	Code          string                    `json:"code"`
	Country       iso_3166.ISO3166          `json:"country"`
	Name          string                    `json:"name"`
	Category      optioner.Option[string]   `json:"category,omitzero"`
	Parent        optioner.Option[ISO31662] `json:"parent,omitzero"`
	AlternateCode optioner.Option[string]   `json:"alternate-code,omitzero"`
	PreviousCode  optioner.Option[string]   `json:"previous-code,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidISO31662 and the field's sentinel (ErrCode, etc.),
// and the cross-field rules wrap their own sentinel (ErrCountryMismatch,
// ErrParentCountry, ErrParentSelf, ErrParentCycle).
//
// Code must be one of the codes in iso-3166-2.json and Name must equal that
// entry's name; see the spec. Lengths are counted in characters (runes).
func (this ISO31662) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	entry, inData := entriesByCode[this.Code]

	if !inData {
		errs = append(errs, errCodeFn("%q is not a code in iso-3166-2.json", this.Code))
	}

	if err := this.Country.Validate(); err != nil {
		errs = append(errs, errCountryFn("%w", err))
	}

	if len(this.Code) < 2 || this.Code[:2] != this.Country.Alpha2Code {
		errs = append(errs, errCountryMismatchFn("%q, %q", this.Code, this.Country.Alpha2Code))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	} else if inData && this.Name != entry.Name {
		errs = append(errs, errNameFn("%q is not the iso-3166-2.json name %q for %q", this.Name, entry.Name, this.Code))
	}

	if this.Category.Defined() {
		if err := categoryValidation.Validate(this.Category.Get()); err != nil {
			errs = append(errs, errCategoryFn("%w", err))
		}
	}

	if this.Parent.Defined() {
		parent := this.Parent.Get()

		if parent.Country.Alpha2Code != this.Country.Alpha2Code {
			errs = append(errs, errParentCountryFn("%q, %q", parent.Country.Alpha2Code, this.Country.Alpha2Code))
		}

		if parent.Code == this.Code {
			errs = append(errs, errParentSelfFn("%q", this.Code))
		} else {
			// Walk the chain with a loop, not recursion: a chain built from bad
			// data can be long, and a recursive walk would overflow the stack.
			seen := map[string]bool{this.Code: true}

			for p := this.Parent; p.Defined(); p = p.Get().Parent {
				code := p.Get().Code

				if seen[code] {
					errs = append(errs, errParentCycleFn("%q", code))
					break
				}

				seen[code] = true
			}
		}
	}

	if this.AlternateCode.Defined() {
		if err := alternateCodeValidation.Validate(this.AlternateCode.Get()); err != nil {
			errs = append(errs, errAlternateCodeFn("%w", err))
		}
	}

	if this.PreviousCode.Defined() {
		if err := previousCodeValidation.Validate(this.PreviousCode.Get()); err != nil {
			errs = append(errs, errPreviousCodeFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISO31662) MarshalJSON() ([]byte, error) {
	type alias ISO31662
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO31662. A JSON null leaves the ISO31662 unchanged.
func (this *ISO31662) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO31662
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	iso := ISO31662(decoded)

	if err := iso.Validate(); err != nil {
		return err
	}

	*this = iso
	return nil
}

// NewISO31662 returns a validated ISO31662 with a new ID and no Category,
// Parent, AlternateCode, or PreviousCode. Set any of those on the result and
// call Validate if they are needed. Code must be one of the codes in
// iso-3166-2.json and name must be that entry's name.
func NewISO31662(code string, country iso_3166.ISO3166, name string) (ISO31662, error) {
	iso := ISO31662{
		Id:      id.Random(),
		Code:    code,
		Country: country,
		Name:    name,
	}

	if err := iso.Validate(); err != nil {
		return ISO31662{}, err
	}

	return iso, nil
}

// MustNewISO31662 is like NewISO31662 but panics if the ISO31662 is invalid.
func MustNewISO31662(code string, country iso_3166.ISO3166, name string) ISO31662 {
	iso, err := NewISO31662(code, country, name)

	if err != nil {
		panic(err)
	}

	return iso
}
