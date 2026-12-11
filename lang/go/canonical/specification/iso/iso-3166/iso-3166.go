// Package iso_3166 implements the ISO 3166-1 entity.
//
// Source of truth: canonical-entities/docs/specifications/iso/iso-3166.md
package iso_3166

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	alpha2Validation    = validation.String[string]("alpha-2-code").Match(regexp.MustCompile(`^[A-Z]{2}$`))
	alpha3Validation    = validation.String[string]("alpha-3-code").Match(regexp.MustCompile(`^[A-Z]{3}$`))
	numericValidation   = validation.String[string]("numeric-code").Match(regexp.MustCompile(`^[0-9]{3}$`))
	shortNameValidation = validation.String[string]("short-name").Min(1).Max(100)
	fullNameValidation  = validation.String[string]("full-name").Min(1).Max(100)

	// ErrInvalid is wrapped by every ISO3166 validation error.
	ErrInvalid = errorer.New("invalid iso 3166-1")
	ErrId      = id.ErrInvalid

	ErrAlpha2    = errorer.New("alpha-2-code")
	ErrAlpha3    = errorer.New("alpha-3-code")
	ErrNumeric   = errorer.New("numeric-code")
	ErrShortName = errorer.New("short-name")
	ErrFullName  = errorer.New("full-name")

	errIdFn        = errorer.Func(ErrInvalid, id.ErrInvalid)
	errAlpha2Fn    = errorer.Func(ErrInvalid, ErrAlpha2)
	errAlpha3Fn    = errorer.Func(ErrInvalid, ErrAlpha3)
	errNumericFn   = errorer.Func(ErrInvalid, ErrNumeric)
	errShortNameFn = errorer.Func(ErrInvalid, ErrShortName)
	errFullNameFn  = errorer.Func(ErrInvalid, ErrFullName)
)

// ISO3166 is one entry in ISO 3166-1: a country or territory, with its alpha-2,
// alpha-3 and numeric codes and its English short and full names.
type ISO3166 struct {
	Id          id.ID                   `json:"id"`
	Alpha2Code  string                  `json:"alpha-2-code"`
	Alpha3Code  string                  `json:"alpha-3-code"`
	NumericCode string                  `json:"numeric-code"`
	ShortName   string                  `json:"short-name"`
	FullName    optioner.Option[string] `json:"full-name,omitzero"`
	Independent bool                    `json:"independent"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. The codes must be in the
// ISO 3166-1 data. Lengths are counted in characters (runes), not bytes.
func (this ISO3166) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := alpha2Validation.Validate(this.Alpha2Code); err != nil {
		errs = append(errs, errAlpha2Fn("%w", err))
	} else if _, ok := iso3166ByAlpha2[this.Alpha2Code]; !ok {
		errs = append(errs, errAlpha2Fn("%q is not an alpha-2 code in iso-3166-1.json", this.Alpha2Code))
	}

	if err := alpha3Validation.Validate(this.Alpha3Code); err != nil {
		errs = append(errs, errAlpha3Fn("%w", err))
	} else if !alpha3Codes[this.Alpha3Code] {
		errs = append(errs, errAlpha3Fn("%q is not an alpha-3 code in iso-3166-1.json", this.Alpha3Code))
	}

	if err := numericValidation.Validate(this.NumericCode); err != nil {
		errs = append(errs, errNumericFn("%w", err))
	} else if !numericCodes[this.NumericCode] {
		errs = append(errs, errNumericFn("%q is not a numeric code in iso-3166-1.json", this.NumericCode))
	}

	if err := shortNameValidation.Validate(this.ShortName); err != nil {
		errs = append(errs, errShortNameFn("%w", err))
	}

	if this.FullName.Defined() {
		if err := fullNameValidation.Validate(this.FullName.Get()); err != nil {
			errs = append(errs, errFullNameFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISO3166) MarshalJSON() ([]byte, error) {
	type alias ISO3166
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded ISO3166.
// The receiver is unchanged on error or JSON null.
func (this *ISO3166) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO3166
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	entry := ISO3166(decoded)

	if err := entry.Validate(); err != nil {
		return err
	}

	*this = entry
	return nil
}

// New returns a validated ISO3166 with a new ID. An empty full name is treated
// as not present.
func New(alpha2, alpha3, numeric, shortName, fullName string, independent bool) (ISO3166, error) {
	entry := ISO3166{
		Id:          id.Random(),
		Alpha2Code:  alpha2,
		Alpha3Code:  alpha3,
		NumericCode: numeric,
		ShortName:   shortName,
		FullName:    optioner.OfZero(fullName),
		Independent: independent,
	}

	if err := entry.Validate(); err != nil {
		return ISO3166{}, err
	}

	return entry, nil
}

// MustNew is like New but panics if the ISO3166 is invalid.
func MustNew(alpha2, alpha3, numeric, shortName, fullName string, independent bool) ISO3166 {
	entry, err := New(alpha2, alpha3, numeric, shortName, fullName, independent)

	if err != nil {
		panic(err)
	}

	return entry
}
