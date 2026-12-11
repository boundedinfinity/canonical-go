// Package country_code implements the Commonwealth Sport CountryCode entity.
//
// Source of truth: canonical-entities/docs/specifications/commonwealth-sport/country-code.md
package country_code

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	codePattern = regexp.MustCompile(`^[A-Z]{3}$`)

	codeValidation = validation.String[string]("code").Match(codePattern)
	nameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalid is wrapped by every CountryCode validation error.
	ErrInvalid = errorer.New("invalid commonwealth sport country code")
	ErrId      = id.ErrInvalid
	ErrCode    = errorer.New("code")
	ErrName    = errorer.New("name")

	errIdFn   = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCodeFn = errorer.Func(ErrInvalid, ErrCode)
	errNameFn = errorer.Func(ErrInvalid, ErrName)
)

// CountryCode is a three-letter code assignment to a Commonwealth Games
// Association. The code identifies the association, not an ISO 3166-1 entry.
type CountryCode struct {
	Id   id.ID  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Lengths are counted in
// characters (runes), not bytes.
func (this CountryCode) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CountryCode) MarshalJSON() ([]byte, error) {
	type alias CountryCode
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountryCode. The receiver is unchanged on error or JSON null.
func (this *CountryCode) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CountryCode
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	code := CountryCode(decoded)

	if err := code.Validate(); err != nil {
		return err
	}

	*this = code
	return nil
}

// New returns a validated CountryCode with a new ID.
func New(code, name string) (CountryCode, error) {
	countryCode := CountryCode{
		Id:   id.Random(),
		Code: code,
		Name: name,
	}

	if err := countryCode.Validate(); err != nil {
		return CountryCode{}, err
	}

	return countryCode, nil
}

// MustNew is like New but panics if the CountryCode is invalid.
func MustNew(code, name string) CountryCode {
	countryCode, err := New(code, name)

	if err != nil {
		panic(err)
	}

	return countryCode
}
