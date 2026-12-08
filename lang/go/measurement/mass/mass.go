package mass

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
	massText = regexp.MustCompile(`^[0-9]+(\.[0-9]+)? (mg|cg|dg|g|dag|hg|kg|t|gr|dr|oz|lb|tn|dwt|oz t|lb t|s ap|dr ap|oz ap|lb ap)$`)

	// ErrInvalidMass is wrapped by every Mass error.
	ErrInvalid = errorer.New("invalid mass")

	// ErrName, ErrDescription and the scheme errors are shared with MassUnit.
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

	errInvalidMassFn = errorer.Func(ErrInvalid)
	errMassAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errMassUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errMassFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroMass is the zero value. It isn't a valid Mass, because its Unit is not
// set.
var ZeroMass = Mass{}

// Mass is an amount of mass in a given unit, e.g. 70.5 kilograms.
//
// It serializes as a string, e.g. "70.5 kg".
type Mass struct {
	Amount float64
	Unit   MassUnit
}

// Convert returns the same mass in unit u, converting through kilograms with
// exact fractions. When either unit's size isn't known, it returns the zero
// Mass.
func (this Mass) Convert(u MassUnit) Mass {
	from, ok := this.Unit.kilogramsF()

	if !ok {
		return ZeroMass
	}

	to, ok := u.kilogramsF()

	if !ok || to == 0 {
		return ZeroMass
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroMass
	}

	fromRat := new(big.Rat).SetFloat64(from)
	toRat := new(big.Rat).SetFloat64(to)

	if fromRat == nil || toRat == nil {
		return ZeroMass
	}

	amount.Mul(amount, fromRat)
	amount.Quo(amount, toRat)

	value, _ := amount.Float64()

	return Mass{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "70.5 kg". It returns the empty string when the unit has no symbol.
func (this Mass) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the Mass is the zero value.
func (this Mass) IsZero() bool {
	return this == ZeroMass
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidMassUnit.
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

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errMassFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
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

// ParseMass returns the Mass written in s, e.g. "70.5 kg", using the units in
// MassUnits. The text is trimmed at both ends first. It returns an error
// wrapping ErrInvalid for anything else.
func ParseMass(s string) (Mass, error) {
	text := strings.TrimSpace(s)

	if !massText.MatchString(text) {
		return ZeroMass, errMassFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroMass, errMassAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findMassUnitBySymbol(MassUnits, symbol); ok {
		return Mass{Amount: amount, Unit: unit}, nil
	}

	return ZeroMass, errMassUnitFn("%q: no mass unit has the symbol %q", s, symbol)
}

// MustParseMass is like ParseMass but panics if s is not a valid mass.
func MustParseMass(s string) Mass {
	m, err := ParseMass(s)

	if err != nil {
		panic(err)
	}

	return m
}
