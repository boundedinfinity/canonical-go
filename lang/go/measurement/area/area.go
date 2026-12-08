// Package area implements the Area and AreaUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/area/area.md
package area

import (
	"encoding/json"
	"math/big"
	"regexp"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	areaText = regexp.MustCompile(`^[0-9]+(\.[0-9]+)? (mm²|cm²|dm²|m²|a|ha|km²|in²|ft²|yd²|rd²|ch²|ac|mi²)$`)

	// ErrInvalid is wrapped by every Area error.
	ErrInvalid = errorer.New("invalid area")

	// ErrName, ErrDescription and the standard errors are shared with
	// AreaUnit.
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

	errInvalidAreaFn = errorer.Func(ErrInvalid)
	errAreaAmountFn  = errorer.Func(ErrInvalid, ErrAmount)
	errAreaUnitFn    = errorer.Func(ErrInvalid, ErrUnit)
	errAreaFormatFn  = errorer.Func(ErrInvalid, ErrFormat)
)

// ZeroArea is the zero value. It isn't a valid Area, because its Unit is
// not set.
var ZeroArea = Area{}

// Area is an amount of area.
//
// It serializes as a string, e.g. "2.5 ha".
type Area struct {
	Amount float64
	Unit   AreaUnit
}

// Convert returns the same area in unit u, converting through square metres with
// exact fractions. When either unit's size isn't known, it returns the zero
// Area.
func (this Area) Convert(u AreaUnit) Area {
	from, ok := this.Unit.SquareMetres()

	if !ok {
		return ZeroArea
	}

	to, ok := u.SquareMetres()

	if !ok || to.Sign() == 0 {
		return ZeroArea
	}

	amount, ok := new(big.Rat).SetString(strconv.FormatFloat(this.Amount, 'f', -1, 64))

	if !ok {
		return ZeroArea
	}

	amount.Mul(amount, from)
	amount.Quo(amount, to)

	value, _ := amount.Float64()

	return Area{Amount: value, Unit: u}
}

// String returns the amount in plain decimal and the unit's symbol, e.g.
// "2.5 ha". It returns the empty string when the unit has no symbol.
func (this Area) String() string {
	symbol, ok := this.Unit.Symbol()

	if !ok {
		return ""
	}

	return strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol
}

// IsZero reports whether the Area is the zero value.
func (this Area) IsZero() bool {
	return this == ZeroArea
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalid and the component's sentinel (ErrAmount or
// ErrUnit). A Unit failure also wraps ErrInvalidAreaUnit. The amount must be finite and >= 0.
func (this Area) Validate() error {
	var errs []error

	if !finite(this.Amount) {
		errs = append(errs, errAreaAmountFn("%v must be a finite number", this.Amount))
	} else if this.Amount < 0 {
		errs = append(errs, errAreaAmountFn("%v must be >= 0", this.Amount))
	}

	if err := this.Unit.Validate(); err != nil {
		errs = append(errs, errAreaUnitFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the Area serializes as
// a string. It returns the validation error for an invalid Area.
func (this Area) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	symbol, ok := this.Unit.Symbol()

	if !ok {
		return nil, errAreaFormatFn("the unit has no symbol")
	}

	return []byte(strconv.FormatFloat(this.Amount, 'f', -1, 64) + " " + symbol), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Area) UnmarshalText(b []byte) error {
	area, err := ParseArea(string(b))

	if err != nil {
		return err
	}

	*this = area
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Area as a JSON string.
func (this Area) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid area. A JSON null leaves the Area unchanged.
func (this *Area) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidAreaFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewArea returns a validated Area.
func NewArea(amount float64, unit AreaUnit) (Area, error) {
	area := Area{
		Amount: amount,
		Unit:   unit,
	}

	if err := area.Validate(); err != nil {
		return ZeroArea, err
	}

	return area, nil
}

// MustNewArea is like NewArea but panics if the Area is invalid.
func MustNewArea(amount float64, unit AreaUnit) Area {
	area, err := NewArea(amount, unit)

	if err != nil {
		panic(err)
	}

	return area
}

// ParseArea returns the Area written in s, e.g. "2.5 ha", using the
// units in AreaUnits. The text is trimmed at both ends first. It returns an
// error wrapping ErrInvalid for anything else.
func ParseArea(s string) (Area, error) {
	text := strings.TrimSpace(s)

	if !areaText.MatchString(text) {
		return ZeroArea, errAreaFormatFn("%q", s)
	}

	space := strings.Index(text, " ")
	amount, err := strconv.ParseFloat(text[:space], 64)

	if err != nil {
		return ZeroArea, errAreaAmountFn("%q: %w", s, err)
	}

	symbol := text[space+1:]

	if unit, ok := findUnitBySymbol(AreaUnits, symbol); ok {
		return Area{Amount: amount, Unit: unit}, nil
	}

	return ZeroArea, errAreaUnitFn("%q: no area unit has the symbol %q", s, symbol)
}

// MustParseArea is like ParseArea but panics if s is not a valid area.
func MustParseArea(s string) Area {
	area, err := ParseArea(s)

	if err != nil {
		panic(err)
	}

	return area
}
