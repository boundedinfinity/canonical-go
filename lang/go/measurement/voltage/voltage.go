// Package voltage implements the Voltage and VoltageUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/voltage/voltage.md
package voltage

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	voltageText = regexp.MustCompile(`^-?[0-9]+(\.[0-9]+)? (nV|µV|mV|V|kV|MV)$`)

	// ErrInvalid is wrapped by every Voltage error.
	ErrInvalid = errorer.New("invalid voltage")

	// ErrName, ErrDescription and the standard errors are shared with
	// VoltageUnit.
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")
	ErrRequired    = errorer.New("required")
	ErrAmount      = errorer.New("amount")
	ErrFormat      = errorer.New("format")
	ErrUnit        = errorer.New("unit")
	ErrIEEE2601    = errorer.New("ieee-260-1")
	ErrUCUM        = errorer.New("ucum")

	errInvalidVoltageFn = errorer.Func(ErrInvalid)
	errVoltageAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errVoltageUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errVoltageFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroVoltage is the zero value. It isn't a valid Voltage, because its Unit is
// not set.
var ZeroVoltage = Voltage{}

// Voltage is the electric potential difference between two points.
//
// It serializes as a string, e.g. "230 V".
type Voltage struct {
	Amount float64
	Unit   VoltageUnit
}

// Convert returns the same voltage in unit u, converting through volts with
// exact fractions. When either unit's size isn't known, it returns the zero
// Voltage.
func (this Voltage) Convert(u VoltageUnit) Voltage {
	from, ok := this.Unit.Volts()

	if !ok {
		return ZeroVoltage
	}

	to, ok := u.Volts()

	if !ok || to.Sign() == 0 {
		return ZeroVoltage
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroVoltage
	}

	amount.Mul(amount, from)
	amount.Quo(amount, to)

	value, _ := amount.Float64()

	return Voltage{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "230 V". It returns the empty string when the unit has no symbol.
func (this Voltage) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the Voltage is the zero value.
func (this Voltage) IsZero() bool {
	return this == ZeroVoltage
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidVoltageUnit. The amount must be finite; it can be negative.
func (this Voltage) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errVoltageAmountFn("%v must be a finite number", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errVoltageUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Voltage serializes as
// a string. It returns the validation error for an invalid Voltage.
func (this Voltage) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errVoltageFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Voltage) UnmarshalText(b []byte) error {
	voltage, err := ParseVoltage(string(b))

	if err != nil {
		return err
	}

	*this = voltage
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Voltage as a JSON string.
func (this Voltage) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid voltage. A JSON null leaves the Voltage unchanged.
func (this *Voltage) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidVoltageFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewVoltage returns a validated Voltage.
func NewVoltage(amount float64, unit VoltageUnit) (Voltage, error) {
	voltage := Voltage{
		Amount: amount,
		Unit:   unit,
	}

	if err := voltage.Validate(); err != nil {
		return ZeroVoltage, err
	}

	return voltage, nil
}

// MustNewVoltage is like NewVoltage but panics if the Voltage is invalid.
func MustNewVoltage(amount float64, unit VoltageUnit) Voltage {
	voltage, err := NewVoltage(amount, unit)

	if err != nil {
		panic(err)
	}

	return voltage
}

// ParseVoltage returns the Voltage written in s, e.g. "230 V", using the
// units in VoltageUnits. The text is trimmed at both ends first. It returns an
// error wrapping ErrInvalid for anything else.
func ParseVoltage(s string) (Voltage, error) {
	text := strings.TrimSpace(s)

	if !voltageText.MatchString(text) {
		return ZeroVoltage, errVoltageFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroVoltage, errVoltageAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findUnitBySymbol(VoltageUnits, symbol); ok {
		return Voltage{Amount: amount, Unit: unit}, nil
	}

	return ZeroVoltage, errVoltageUnitFn("%q: no voltage unit has the symbol %q", s, symbol)
}

// MustParseVoltage is like ParseVoltage but panics if s is not a valid voltage.
func MustParseVoltage(s string) Voltage {
	voltage, err := ParseVoltage(s)

	if err != nil {
		panic(err)
	}

	return voltage
}
