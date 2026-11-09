package mass

// Source of truth: domain-model/measurement/mass/mass.md

import (
	"cmp"
	"encoding/json"
	"math"
	"regexp"
	"strconv"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	massText = regexp.MustCompile(`^([0-9]+(?:\.[0-9]+)?) (\S.*)$`)

	// ErrInvalidMass is wrapped by every Mass parse and validation error.
	ErrInvalidMass = errorer.New("invalid mass")
	ErrAmount      = errorer.New("amount")
	ErrUnit        = errorer.New("unit")

	errInvalidMassFn = errorer.Func(ErrInvalidMass)
	errMassAmountFn  = errorer.Func(ErrInvalidMass, ErrAmount)
	errMassUnitFn    = errorer.Func(ErrInvalidMass, ErrUnit)
)

// ZeroMass is the zero value. It is not a valid Mass, because its Unit is not
// set.
var ZeroMass = Mass{}

// Mass is an amount of mass in a given unit, e.g. 12.5 kilograms.
//
// It serializes as a string, e.g. "12.5 kg".
type Mass struct {
	Amount float64
	Unit   MassUnit
}

// Convert returns the same mass in unit u, converting through kilograms.
// The result for an invalid Mass or unit is undefined.
func (this Mass) Convert(u MassUnit) Mass {
	return Mass{
		Amount: this.Amount * this.Unit.Kilograms() / u.Kilograms(),
		Unit:   u,
	}
}

// Compare returns -1, 0, or 1 as this mass is less than, equal to, or greater
// than other, comparing both in kilograms.
func (this Mass) Compare(other Mass) int {
	return cmp.Compare(this.Amount*this.Unit.Kilograms(), other.Amount*other.Unit.Kilograms())
}

// GreaterThan reports whether this mass is greater than other, comparing both
// in kilograms. It is the same as Compare returning 1.
func (this Mass) GreaterThan(other Mass) bool {
	return this.Compare(other) == 1
}

// LessThan reports whether this mass is less than other, comparing both in
// kilograms. It is the same as Compare returning -1.
func (this Mass) LessThan(other Mass) bool {
	return this.Compare(other) == -1
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "12.5 kg".
func (this Mass) String() string {
	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + this.Unit.String()
}

// IsZero reports whether the Mass is the zero value.
func (this Mass) IsZero() bool {
	return this == ZeroMass
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalidMass and the component's sentinel (ErrAmount
// or ErrUnit). A Unit failure also wraps ErrInvalidMassUnit.
func (this Mass) Validate() error {
	var errs []error

	if math.IsNaN(this.Amount) || math.IsInf(this.Amount, 0) {
		errs = append(errs, errMassAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errMassAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errMassUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Mass serializes as a
// string. It returns the validation error for an invalid Mass.
func (this Mass) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Mass) UnmarshalText(b []byte) error {
	m, err := ParseMass(string(b))

	if err != nil {
		return err
	}

	*this = m
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Mass as a JSON string.
// It returns the validation error for an invalid Mass.
func (this Mass) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string
// containing a valid mass. A JSON null leaves the Mass unchanged.
func (this *Mass) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidMassFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewMass returns a validated Mass.
func NewMass(amount float64, unit MassUnit) (Mass, error) {
	m := Mass{
		Amount: amount,
		Unit:   unit,
	}

	if err := m.Validate(); err != nil {
		return ZeroMass, err
	}

	return m, nil
}

// MustNewMass is like NewMass but panics if the Mass is invalid.
func MustNewMass(amount float64, unit MassUnit) Mass {
	m, err := NewMass(amount, unit)

	if err != nil {
		panic(err)
	}

	return m
}

// ParseMass returns the Mass represented by s: an amount of digits with an
// optional decimal part, one space, then a unit symbol or name ("12.5 kg",
// "3 pound"). It returns an error wrapping ErrInvalidMass for anything else.
func ParseMass(s string) (Mass, error) {
	match := massText.FindStringSubmatch(s)

	if match == nil {
		return ZeroMass, errInvalidMassFn("%q", s)
	}

	amount, err := strconv.ParseFloat(match[1], 64)

	if err != nil {
		return ZeroMass, errMassAmountFn("%q: %w", s, err)
	}

	unit, err := ParseMassUnit(match[2])

	if err != nil {
		return ZeroMass, errMassUnitFn("%q: %w", s, err)
	}

	return Mass{Amount: amount, Unit: unit}, nil
}

// MustParseMass is like ParseMass but panics if s is not a valid mass.
func MustParseMass(s string) Mass {
	m, err := ParseMass(s)

	if err != nil {
		panic(err)
	}

	return m
}
