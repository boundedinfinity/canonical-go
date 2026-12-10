// Package iata implements the ICAO Location Indicator entity.
//
// Source of truth: canonical-entities/docs/specifications/iata/location-indicator.md
package icao

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	codeValidation = validation.String[string]("code").Match(regexp.MustCompile(`^[A-Z]{4}$`))
	nameValidation = validation.String[string]("airport-name").Min(1).Max(100)

	// ErrInvalid is wrapped by every LocationIndicator validation error.
	ErrInvalid = errorer.New("invalid icao location indicator")
	ErrCode    = errorer.New("code")
	ErrName    = errorer.New("airport-name")

	errIdFn   = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCodeFn = errorer.Func(ErrInvalid, ErrCode)
	errNameFn = errorer.Func(ErrInvalid, ErrName)
)

// LocationIndicator is a four-letter location indicator the ICAO assigns to a physical airport.
type LocationIndicator struct {
	Id          id.ID  `json:"id"`
	Code        string `json:"code"`
	AirportName string `json:"airport-name"`
}

// Validate checks every field. A code need not appear in the reference
// snapshot to pass.
func (this LocationIndicator) Validate() error {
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
func (this LocationIndicator) MarshalJSON() ([]byte, error) {
	type alias LocationIndicator
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LocationIndicator.
func (this *LocationIndicator) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LocationIndicator
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	code := LocationIndicator(decoded)

	if err := code.Validate(); err != nil {
		return err
	}

	*this = code
	return nil
}

// New returns a validated LocationIndicator with a new ID.
func New(code, name string) (LocationIndicator, error) {
	airport := LocationIndicator{Id: id.Random(), Code: code, AirportName: name}

	if err := airport.Validate(); err != nil {
		return LocationIndicator{}, err
	}

	return airport, nil
}

// MustNew is like New but panics if the LocationIndicator is invalid.
func MustNew(code, name string) LocationIndicator {
	airport, err := New(code, name)

	if err != nil {
		panic(err)
	}

	return airport
}
