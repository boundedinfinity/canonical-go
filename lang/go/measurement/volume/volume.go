// Package volume implements the Volume and VolumeUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/volume/volume.md
package volume

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	volumeText = regexp.MustCompile(`^[0-9]+(\.[0-9]+)? (mL|cL|dL|L|daL|hL|kL|mm³|cm³|dm³|m³|in³|ft³|yd³|cd|gi|gal|fl dr|fl oz|pk|bu)$`)

	// ErrInvalid is wrapped by every Volume error.
	ErrInvalid = errorer.New("invalid volume")

	// ErrName, ErrDescription and the standard errors are shared with
	// VolumeUnit.
	ErrName                        = errorer.New("name")
	ErrDescription                 = errorer.New("description")
	ErrRequired                    = errorer.New("required")
	ErrAmount                      = errorer.New("amount")
	ErrFormat                      = errorer.New("format")
	ErrUnit                        = errorer.New("unit")
	ErrIEEE2601                    = errorer.New("ieee-260-1")
	ErrNISTHandbook44              = errorer.New("nist-handbook-44")
	ErrUKWeightsAndMeasuresAct1985 = errorer.New("uk-weights-and-measures-act-1985")
	ErrUCUM                        = errorer.New("ucum")

	errInvalidVolumeFn = errorer.Func(ErrInvalid)
	errVolumeAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errVolumeUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errVolumeFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroVolume is the zero value. It isn't a valid Volume, because its Unit is
// not set.
var ZeroVolume = Volume{}

// Volume is an amount of volume.
//
// It serializes as a string, e.g. "2.5 L".
type Volume struct {
	Amount float64
	Unit   VolumeUnit
}

// Convert returns the same volume in unit u, converting through cubic metres with
// exact fractions. When either unit's size isn't known, it returns the zero
// Volume.
func (this Volume) Convert(u VolumeUnit) Volume {
	from, ok := this.Unit.CubicMetres()

	if !ok {
		return ZeroVolume
	}

	to, ok := u.CubicMetres()

	if !ok || to.Sign() == 0 {
		return ZeroVolume
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroVolume
	}

	amount.Mul(amount, from)
	amount.Quo(amount, to)

	value, _ := amount.Float64()

	return Volume{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "2.5 L". It returns the empty string when the unit has no symbol.
func (this Volume) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the Volume is the zero value.
func (this Volume) IsZero() bool {
	return this == ZeroVolume
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidVolumeUnit. The amount must be finite and >= 0.
func (this Volume) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errVolumeAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errVolumeAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errVolumeUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Volume serializes as
// a string. It returns the validation error for an invalid Volume.
func (this Volume) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errVolumeFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Volume) UnmarshalText(b []byte) error {
	volume, err := ParseVolume(string(b))

	if err != nil {
		return err
	}

	*this = volume
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Volume as a JSON string.
func (this Volume) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid volume. A JSON null leaves the Volume unchanged.
func (this *Volume) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidVolumeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewVolume returns a validated Volume.
func NewVolume(amount float64, unit VolumeUnit) (Volume, error) {
	volume := Volume{
		Amount: amount,
		Unit:   unit,
	}

	if err := volume.Validate(); err != nil {
		return ZeroVolume, err
	}

	return volume, nil
}

// MustNewVolume is like NewVolume but panics if the Volume is invalid.
func MustNewVolume(amount float64, unit VolumeUnit) Volume {
	volume, err := NewVolume(amount, unit)

	if err != nil {
		panic(err)
	}

	return volume
}

// ParseVolume returns the Volume written in s, e.g. "2.5 L", using the
// units in VolumeUnits. The text is trimmed at both ends first. It returns an
// error wrapping ErrInvalid for anything else.
func ParseVolume(s string) (Volume, error) {
	text := strings.TrimSpace(s)

	if !volumeText.MatchString(text) {
		return ZeroVolume, errVolumeFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroVolume, errVolumeAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findUnitBySymbol(VolumeUnits, symbol); ok {
		return Volume{Amount: amount, Unit: unit}, nil
	}

	return ZeroVolume, errVolumeUnitFn("%q: no volume unit has the symbol %q", s, symbol)
}

// MustParseVolume is like ParseVolume but panics if s is not a valid volume.
func MustParseVolume(s string) Volume {
	volume, err := ParseVolume(s)

	if err != nil {
		panic(err)
	}

	return volume
}
