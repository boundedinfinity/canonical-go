package length

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	lengthText = regexp.MustCompile(`^[0-9]+(?:\.[0-9]+)? (nm|µm|mm|cm|dm|m|dam|hm|km|in|ft|yd|rd|fur|mi|li|ch)$`)

	// ErrInvalid is wrapped by every Length error.
	ErrInvalid = errorer.New("invalid length")

	// ErrName, ErrDescription and the scheme errors are shared with
	// LengthUnit.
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

	errInvalidLengthFn = errorer.Func(ErrInvalid)
	errAmountFn        = errorer.Func(ErrInvalid, ErrAmount)
	errUnitFn          = errorer.Func(ErrInvalid, ErrUnit)
	errFormatFn        = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroLength is the zero value. It isn't a valid Length, because its Unit is
// not set.
var ZeroLength = Length{}

// Length is an amount of length in a given unit, e.g. 1.8 metres.
//
// It serializes as a string, e.g. "1.8 m".
type Length struct {
	Amount float64
	Unit   LengthUnit
}

// Convert returns the same length in unit u, converting through metres with
// exact fractions, so the international and survey units don't drift. When
// either unit's size isn't known, it returns the zero Length.
func (this Length) Convert(u LengthUnit) Length {
	from, ok := this.Unit.metresF()

	if !ok {
		return ZeroLength
	}

	to, ok := u.metresF()

	if !ok || to == 0 {
		return ZeroLength
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroLength
	}

	fromRat := new(big.Rat).SetFloat64(from)
	toRat := new(big.Rat).SetFloat64(to)

	if fromRat == nil || toRat == nil {
		return ZeroLength
	}

	amount.Mul(amount, fromRat)
	amount.Quo(amount, toRat)

	value, _ := amount.Float64()

	return Length{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "1.8 m". It returns the empty string when the unit has no symbol.
func (this Length) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the Length is the zero value.
func (this Length) IsZero() bool {
	return this == ZeroLength
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidLengthUnit.
func (this Length) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Length serializes as
// a string. It returns the validation error for an invalid Length.
func (this Length) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Length) UnmarshalText(b []byte) error {
	length, err := ParseLength(string(b))

	if err != nil {
		return err
	}

	*this = length
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Length as a JSON string.
func (this Length) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid length. A JSON null leaves the Length unchanged.
func (this *Length) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidLengthFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewLength returns a validated Length.
func NewLength(amount float64, unit LengthUnit) (Length, error) {
	length := Length{
		Amount: amount,
		Unit:   unit,
	}

	if err := length.Validate(); err != nil {
		return ZeroLength, err
	}

	return length, nil
}

// MustNewLength is like NewLength but panics if the Length is invalid.
func MustNewLength(amount float64, unit LengthUnit) Length {
	length, err := NewLength(amount, unit)

	if err != nil {
		panic(err)
	}

	return length
}

// ParseLength returns the Length written in s, e.g. "1.8 m", using the units
// in LengthUnits. The text is trimmed at both ends first. It returns an error
// wrapping ErrInvalid for anything else.
func ParseLength(s string) (Length, error) {
	text := strings.TrimSpace(s)

	if !lengthText.MatchString(text) {
		return ZeroLength, errFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroLength, errAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findUnitBySymbol(LengthUnits, symbol); ok {
		return Length{Amount: amount, Unit: unit}, nil
	}

	return ZeroLength, errUnitFn("%q: no length unit has the symbol %q", s, symbol)
}

// MustParseLength is like ParseLength but panics if s is not a valid length.
func MustParseLength(s string) Length {
	length, err := ParseLength(s)

	if err != nil {
		panic(err)
	}

	return length
}
