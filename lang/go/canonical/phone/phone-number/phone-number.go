// Package phone_number implements the PhoneNumber canonical-entity.
//
// Source of truth: canonical-entities/docs/phone/phone-number.md
package phone_number

import (
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	countryCodeValidation               = validation.Integer[int]("country-code").Min(1).Max(999)
	nationalSignificantNumberValidation = validation.String[string]("national-significant-number").Match(regexp.MustCompile(`^[0-9]+$`))
	e164Validation                      = validation.String[string]("e164").Min(1)
	extensionValidation                 = validation.String[string]("extension").Min(1).Max(40)

	// ErrInvalid is wrapped by every PhoneNumber validation error.
	ErrInvalid = errorer.New("invalid phone number")
	ErrId      = id.ErrInvalid

	ErrCountryCode               = errorer.New("country-code")
	ErrNationalSignificantNumber = errorer.New("national-significant-number")
	ErrE164                      = errorer.New("e164")
	ErrRegion                    = errorer.New("region")
	ErrExtension                 = errorer.New("extension")

	errIdFn                        = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCountryCodeFn               = errorer.Func(ErrInvalid, ErrCountryCode)
	errNationalSignificantNumberFn = errorer.Func(ErrInvalid, ErrNationalSignificantNumber)
	errE164Fn                      = errorer.Func(ErrInvalid, ErrE164)
	errRegionFn                    = errorer.Func(ErrInvalid, ErrRegion)
	errExtensionFn                 = errorer.Func(ErrInvalid, ErrExtension)
)

// e164Of returns the E.164 form of a number: "+", the country code written as
// its decimal digits with no padding, then the national significant number.
func e164Of(countryCode int, nationalSignificantNumber string) string {
	return "+" + strconv.Itoa(countryCode) + nationalSignificantNumber
}

// PhoneNumber is a telephone number in international E.164 form: its country
// code, its national significant number (the digits within the country, with
// the national trunk prefix removed), the derived E.164 form, the country or
// territory it belongs to and an optional extension.
//
// E164 is derived: New and UnmarshalJSON compute it from CountryCode and
// NationalSignificantNumber, so it is never supplied as a constructor argument
// and a value decoded from JSON is ignored.
type PhoneNumber struct {
	Id                        id.ID                   `json:"id"`
	CountryCode               int                     `json:"country-code"`
	NationalSignificantNumber string                  `json:"national-significant-number"`
	E164                      string                  `json:"e164"`
	Region                    iso_3166.ISO3166        `json:"region"`
	Extension                 optioner.Option[string] `json:"extension,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Lengths are counted in
// characters (runes), not bytes.
func (this PhoneNumber) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	countryCodeValid := true

	if err := countryCodeValidation.Validate(this.CountryCode); err != nil {
		countryCodeValid = false
		errs = append(errs, errCountryCodeFn("%w", err))
	}

	nationalValid := true

	if err := nationalSignificantNumberValidation.Validate(this.NationalSignificantNumber); err != nil {
		nationalValid = false
		errs = append(errs, errNationalSignificantNumberFn("%w", err))
	}

	if err := e164Validation.Validate(this.E164); err != nil {
		errs = append(errs, errE164Fn("%w", err))
	} else if countryCodeValid && nationalValid {
		// E.164 is derived, so a literal that carries a contradictory value is
		// an error, not something to silently overwrite.
		if expected := e164Of(this.CountryCode, this.NationalSignificantNumber); this.E164 != expected {
			errs = append(errs, errE164Fn("must be %q for this country code and national significant number, got %q",
				e164Of(this.CountryCode, this.NationalSignificantNumber), this.E164))
		}
	}

	if err := this.Region.Validate(); err != nil {
		errs = append(errs, errRegionFn("%w", err))
	}

	if this.Extension.Defined() {
		if err := extensionValidation.Validate(this.Extension.Get()); err != nil {
			errs = append(errs, errExtensionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PhoneNumber) MarshalJSON() ([]byte, error) {
	type alias PhoneNumber
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PhoneNumber. E164 is computed from CountryCode and NationalSignificantNumber,
// so a value supplied in the JSON is ignored. The receiver is unchanged on
// error or JSON null.
func (this *PhoneNumber) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PhoneNumber
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	phoneNumber := PhoneNumber(decoded)
	phoneNumber.E164 = e164Of(phoneNumber.CountryCode, phoneNumber.NationalSignificantNumber)

	if err := phoneNumber.Validate(); err != nil {
		return err
	}

	*this = phoneNumber
	return nil
}

// New returns a validated PhoneNumber with a new ID. E164 is computed from the
// country code and national significant number. An empty extension is treated
// as not present.
func New(countryCode int, nationalSignificantNumber string, region iso_3166.ISO3166, extension string) (PhoneNumber, error) {
	phoneNumber := PhoneNumber{
		Id:                        id.Random(),
		CountryCode:               countryCode,
		NationalSignificantNumber: nationalSignificantNumber,
		E164:                      e164Of(countryCode, nationalSignificantNumber),
		Region:                    region,
		Extension:                 optioner.OfZero(extension),
	}

	if err := phoneNumber.Validate(); err != nil {
		return PhoneNumber{}, err
	}

	return phoneNumber, nil
}

// MustNew is like New but panics if the PhoneNumber is invalid.
func MustNew(countryCode int, nationalSignificantNumber string, region iso_3166.ISO3166, extension string) PhoneNumber {
	phoneNumber, err := New(countryCode, nationalSignificantNumber, region, extension)

	if err != nil {
		panic(err)
	}

	return phoneNumber
}
