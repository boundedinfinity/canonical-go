// Package iata implements the IATA Airport Code entity.
//
// Source of truth: canonical-entities/docs/specifications/iata/airport-code.md
package iata

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	codeValidation = validation.String[string]("code").Match(regexp.MustCompile(`^[A-Z]{3}$`))
	nameValidation = validation.String[string]("airport-name").Min(1).Max(100)

	// ErrInvalid is wrapped by every AirportCode validation error.
	ErrInvalid = errorer.New("invalid iata airport code")
	ErrCode    = errorer.New("code")
	ErrName    = errorer.New("airport-name")

	errIdFn   = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCodeFn = errorer.Func(ErrInvalid, ErrCode)
	errNameFn = errorer.Func(ErrInvalid, ErrName)
)

// AirportCode is a three-letter code the IATA assigns to a physical airport.
type AirportCode struct {
	Id          id.ID  `json:"id"`
	Code        string `json:"code"`
	AirportName string `json:"airport-name"`
}

// Validate checks every field. A code need not appear in the reference
// snapshot to pass.
func (this AirportCode) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	if err := nameValidation.Validate(this.AirportName); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AirportCode) MarshalJSON() ([]byte, error) {
	type alias AirportCode
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AirportCode.
func (this *AirportCode) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AirportCode
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	code := AirportCode(decoded)

	if err := code.Validate(); err != nil {
		return err
	}

	*this = code
	return nil
}

// New returns a validated AirportCode with a new ID.
func New(code, name string) (AirportCode, error) {
	airport := AirportCode{Id: id.Random(), Code: code, AirportName: name}

	if err := airport.Validate(); err != nil {
		return AirportCode{}, err
	}

	return airport, nil
}

// MustNew is like New but panics if the AirportCode is invalid.
func MustNew(code, name string) AirportCode {
	airport, err := New(code, name)

	if err != nil {
		panic(err)
	}

	return airport
}
