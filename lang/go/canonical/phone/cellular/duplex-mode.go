// Package cellular implements the cellular duplex mode entity.
//
// Source of truth: canonical-entities/docs/phone/cellular/duplex-mode.md
//
// TODO: cellular-band.md is not implemented: its Uplink and Downlink fields use
// /docs/measurement/frequency/frequency-range.md, which does not exist in
// canonical-entities, so that model cannot be built faithfully yet.
package cellular

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	abbreviationValidation = validation.String[string]("abbreviation").OneOf("FDD", "TDD", "SDL", "SDO")
	nameValidation         = validation.String[string]("name").OneOf(
		"Frequency Division Duplex", "Time Division Duplex", "Supplemental Downlink", "Standalone Downlink Only",
	)

	// ErrInvalid is wrapped by every DuplexMode validation error.
	ErrInvalid      = errorer.New("invalid duplex mode")
	ErrAbbreviation = errorer.New("abbreviation")
	ErrName         = errorer.New("name")
	ErrPairing      = errorer.New("abbreviation and name")

	errIdFn           = errorer.Func(ErrInvalid, id.ErrInvalid)
	errAbbreviationFn = errorer.Func(ErrInvalid, ErrAbbreviation)
	errNameFn         = errorer.Func(ErrInvalid, ErrName)
	errPairingFn      = errorer.Func(ErrInvalid, ErrPairing)
)

// DuplexMode is the way a cellular band divides its uplink from its downlink.
type DuplexMode struct {
	Id           id.ID  `json:"id"`
	Abbreviation string `json:"abbreviation"`
	Name         string `json:"name"`
}

// Validate checks every field and returns all failures joined together. The
// abbreviation and name must name the same mode.
func (this DuplexMode) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := abbreviationValidation.Validate(this.Abbreviation); err != nil {
		errs = append(errs, errAbbreviationFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Abbreviation != "" && this.Name != "" && duplexModeName[this.Abbreviation] != this.Name {
		errs = append(errs, errPairingFn("%q does not pair with %q", this.Abbreviation, this.Name))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler, writing the abbreviation as the spec
// asks.
func (this DuplexMode) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.Abbreviation)
}

// UnmarshalJSON implements json.Unmarshaler. It accepts the abbreviation or an
// object, validates it, and leaves the receiver unchanged on error or null.
func (this *DuplexMode) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var abbreviation string

	if err := json.Unmarshal(data, &abbreviation); err == nil {
		mode, ok := duplexModeByAbbreviation[abbreviation]

		if !ok {
			return errAbbreviationFn("%q is not a duplex mode", abbreviation)
		}

		*this = mode
		return nil
	}

	type alias DuplexMode
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	mode := DuplexMode(decoded)

	if err := mode.Validate(); err != nil {
		return err
	}

	*this = mode
	return nil
}

// New returns a validated DuplexMode with a new ID.
func New(abbreviation, name string) (DuplexMode, error) {
	mode := DuplexMode{
		Id:           id.Random(),
		Abbreviation: abbreviation,
		Name:         name,
	}

	if err := mode.Validate(); err != nil {
		return DuplexMode{}, err
	}

	return mode, nil
}

// MustNew is like New but panics if the DuplexMode is invalid.
func MustNew(abbreviation, name string) DuplexMode {
	mode, err := New(abbreviation, name)

	if err != nil {
		panic(err)
	}

	return mode
}
