// Package current implements the ElectricCurrent and ElectricCurrentUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/electric-current/electric-current.md
package electric_current

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	currentText = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)? (nA|µA|mA|A|kA)$`)

	// ErrInvalid is wrapped by every ElectricCurrent error.
	ErrInvalid = errorer.New("invalid electric current")

	// ErrName, ErrDescription and the standard errors are shared with
	// ElectricCurrentUnit.
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")
	ErrRequired    = errorer.New("required")
	ErrAmount      = errorer.New("amount")
	ErrFormat      = errorer.New("format")
	ErrUnit        = errorer.New("unit")
	ErrIEEE2601    = errorer.New("ieee-260-1")
	ErrUCUM        = errorer.New("ucum")

	errInvalidElectricCurrentFn = errorer.Func(ErrInvalid)
	errElectricCurrentAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errElectricCurrentUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errElectricCurrentFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroElectricCurrent is the zero value. It isn't a valid ElectricCurrent, because its Unit is
// not set.
var ZeroElectricCurrent = ElectricCurrent{}

// ElectricCurrent is the electric potential difference between two points.
//
// It serializes as a string, e.g. "230 V".
type ElectricCurrent struct {
	Amount float64
	Unit   ElectricCurrentUnit
}

// Convert returns the same current in unit u, converting through volts with
// exact fractions. When either unit's size isn't known, it returns the zero
// ElectricCurrent.
func (this ElectricCurrent) Convert(u ElectricCurrentUnit) ElectricCurrent {
	from, ok := this.Unit.Amperes()

	if !ok {
		return ZeroElectricCurrent
	}

	to, ok := u.Amperes()

	if !ok || to.Sign() == 0 {
		return ZeroElectricCurrent
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroElectricCurrent
	}

	amount.Mul(amount, from)
	amount.Quo(amount, to)

	value, _ := amount.Float64()

	return ElectricCurrent{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "230 V". It returns the empty string when the unit has no symbol.
func (this ElectricCurrent) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the ElectricCurrent is the zero value.
func (this ElectricCurrent) IsZero() bool {
	return this == ZeroElectricCurrent
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidElectricCurrentUnit. The amount must be finite; it can be negative.
func (this ElectricCurrent) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errElectricCurrentAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errElectricCurrentUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the ElectricCurrent serializes as
// a string. It returns the validation error for an invalid ElectricCurrent.
func (this ElectricCurrent) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errElectricCurrentFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *ElectricCurrent) UnmarshalText(b []byte) error {
	current, err := ParseElectricCurrent(string(b))

	if err != nil {
		return err
	}

	*this = current
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the ElectricCurrent as a JSON string.
func (this ElectricCurrent) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid current. A JSON null leaves the ElectricCurrent unchanged.
func (this *ElectricCurrent) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidElectricCurrentFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewElectricCurrent returns a validated ElectricCurrent.
func NewElectricCurrent(amount float64, unit ElectricCurrentUnit) (ElectricCurrent, error) {
	current := ElectricCurrent{
		Amount: amount,
		Unit:   unit,
	}

	if err := current.Validate(); err != nil {
		return ZeroElectricCurrent, err
	}

	return current, nil
}

// MustNewElectricCurrent is like NewElectricCurrent but panics if the ElectricCurrent is invalid.
func MustNewElectricCurrent(amount float64, unit ElectricCurrentUnit) ElectricCurrent {
	current, err := NewElectricCurrent(amount, unit)

	if err != nil {
		panic(err)
	}

	return current
}

// ParseElectricCurrent returns the ElectricCurrent written in s, e.g. "230 V", using the
// units in ElectricCurrentUnits. The text is trimmed at both ends first. It returns an
// error wrapping ErrInvalid for anything else.
func ParseElectricCurrent(s string) (ElectricCurrent, error) {
	text := strings.TrimSpace(s)

	if !currentText.MatchString(text) {
		return ZeroElectricCurrent, errElectricCurrentFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroElectricCurrent, errElectricCurrentAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findUnitBySymbol(ElectricCurrentUnits, symbol); ok {
		return ElectricCurrent{Amount: amount, Unit: unit}, nil
	}

	return ZeroElectricCurrent, errElectricCurrentUnitFn("%q: no electric current unit has the symbol %q", s, symbol)
}

// MustParseElectricCurrent is like ParseElectricCurrent but panics if s is not a valid current.
func MustParseElectricCurrent(s string) ElectricCurrent {
	current, err := ParseElectricCurrent(s)

	if err != nil {
		panic(err)
	}

	return current
}
