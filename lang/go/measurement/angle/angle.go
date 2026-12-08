// Package angle implements the Angle and AngleUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/angle/angle.md
package angle

import (
	"encoding/json"
	"math"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	angleText = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)?( (rad|mrad|µrad|gon)|°|′|″)$`)

	// ErrInvalid is wrapped by every Angle error.
	ErrInvalid = errorer.New("invalid angle")

	// ErrName, ErrDescription and the standard errors are shared with
	// AngleUnit.
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")
	ErrRequired    = errorer.New("required")
	ErrAmount      = errorer.New("amount")
	ErrFormat      = errorer.New("format")
	ErrUnit        = errorer.New("unit")
	ErrIEEE2601    = errorer.New("ieee-260-1")
	ErrUCUM        = errorer.New("ucum")

	errInvalidAngleFn = errorer.Func(ErrInvalid)
	errAngleAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errAngleUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errAngleFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroAngle is the zero value. It isn't a valid Angle, because its Unit is not
// set.
var ZeroAngle = Angle{}

// Angle is an amount of turn between two lines or directions in a given unit,
// e.g. 45 degrees.
//
// It serializes as a string, e.g. "45°".
type Angle struct {
	Amount float64
	Unit   AngleUnit
}

// Convert returns the same angle in unit u, converting through radians. Two
// units that are both multiples of π convert with exact fractions, so π
// cancels; a conversion to or from the radian uses a floating-point π. When
// either unit's size isn't known, it returns the zero Angle.
func (this Angle) Convert(u AngleUnit) Angle {
	from, fromPi, ok := this.Unit.radians()

	if !ok {
		return ZeroAngle
	}

	to, toPi, ok := u.radians()

	if !ok || to.Sign() == 0 {
		return ZeroAngle
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroAngle
	}

	amount.Mul(amount, from)
	amount.Quo(amount, to)

	value, _ := amount.Float64()

	switch {
	case fromPi && !toPi:
		value *= math.Pi
	case !fromPi && toPi:
		value /= math.Pi
	}

	return Angle{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "45°" or "1.5 rad". It returns the empty string when the unit has no symbol.
func (this Angle) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + separator(symbol) + symbol
}

// IsZero reports whether the Angle is the zero value.
func (this Angle) IsZero() bool {
	return this == ZeroAngle
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidAngleUnit. The amount must be
// finite; it can be negative or more than one full turn.
func (this Angle) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errAngleAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errAngleUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Angle serializes as a
// string. It returns the validation error for an invalid Angle.
func (this Angle) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errAngleFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + separator(symbol) + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Angle) UnmarshalText(b []byte) error {
	angle, err := ParseAngle(string(b))

	if err != nil {
		return err
	}

	*this = angle
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Angle as a JSON string.
func (this Angle) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid angle. A JSON null leaves the Angle unchanged.
func (this *Angle) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidAngleFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewAngle returns a validated Angle.
func NewAngle(amount float64, unit AngleUnit) (Angle, error) {
	angle := Angle{
		Amount: amount,
		Unit:   unit,
	}

	if err := angle.Validate(); err != nil {
		return ZeroAngle, err
	}

	return angle, nil
}

// MustNewAngle is like NewAngle but panics if the Angle is invalid.
func MustNewAngle(amount float64, unit AngleUnit) Angle {
	angle, err := NewAngle(amount, unit)

	if err != nil {
		panic(err)
	}

	return angle
}

// ParseAngle returns the Angle written in s, e.g. "45°" or "1.5 rad", using
// the units in AngleUnits. The text is trimmed at both ends first. It returns
// an error wrapping ErrInvalid for anything else.
func ParseAngle(s string) (Angle, error) {
	text := strings.TrimSpace(s)

	if !angleText.MatchString(text) {
		return ZeroAngle, errAngleFormatFn("%q", s)
	}

	// The degree, minute and second symbols follow the amount with no space,
	// so the amount ends at the first character that can't be part of it.
	split := strings.IndexFunc(text, func(r rune) bool {
		return r != '-' && r != '.' && (r < '0' || r > '9')
	})

	amount, err := strconv.ParseFloat(text[:split], 64)

	if err != nil {
		return ZeroAngle, errAngleAmountFn("%q: %w", s, err)
	}

	symbol := strings.TrimSpace(text[split:])

	if unit, ok := findUnitBySymbol(AngleUnits, symbol); ok {
		return Angle{Amount: amount, Unit: unit}, nil
	}

	return ZeroAngle, errAngleUnitFn("%q: no angle unit has the symbol %q", s, symbol)
}

// MustParseAngle is like ParseAngle but panics if s is not a valid angle.
func MustParseAngle(s string) Angle {
	angle, err := ParseAngle(s)

	if err != nil {
		panic(err)
	}

	return angle
}

// separator returns the space written before a symbol, which is none for the
// degree, minute and second symbols.
func separator(symbol string) string {
	switch symbol {
	case "°", "′", "″":
		return ""
	}

	return " "
}
