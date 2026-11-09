// Package mass implements the Mass and Mass Unit data types.
//
// Source of truth: domain-model/measurement/mass/mass.md,
// domain-model/measurement/mass/mass-unit.md
package mass

import (
	"encoding/json"
	"strconv"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

// ErrInvalidMassUnit is returned when a value is not a valid unit of mass.
var ErrInvalidMassUnit = errorer.New("invalid mass unit")
var errInvalidMassUnitFn = errorer.Func(ErrInvalidMassUnit)

// MassUnit is a unit of mass, such as the kilogram or the pound.
//
// It serializes as its symbol, e.g. "kg".
type MassUnit int

const (
	Microgram MassUnit = iota + 1
	Milligram
	Gram
	Kilogram
	Quintal
	Tonne
	Grain
	Dram
	Ounce
	Pound
	Stone
	Quarter
	Cental
	Hundredweight
	Ton
	Pennyweight
	Scruple
	ApothecariesDrachm
	ApothecariesOunce
	Slug
)

// ZeroMassUnit is the zero value. It is not a valid MassUnit.
var ZeroMassUnit = MassUnit(0)

// MassUnits lists every MassUnit, in the order of the spec's Values table.
var MassUnits = []MassUnit{
	Microgram, Milligram, Gram, Kilogram, Quintal, Tonne,
	Grain, Dram, Ounce, Pound, Stone, Quarter, Cental, Hundredweight, Ton,
	Pennyweight, Scruple, ApothecariesDrachm, ApothecariesOunce, Slug,
}

var massUnitInfo = [...]struct {
	name      string
	symbol    string
	kilograms float64
}{
	{},
	{"Microgram", "µg", 0.000000001},
	{"Milligram", "mg", 0.000001},
	{"Gram", "g", 0.001},
	{"Kilogram", "kg", 1},
	{"Quintal", "q", 100},
	{"Tonne", "t", 1000},
	{"Grain", "gr", 0.00006479891},
	{"Dram", "dr", 0.0017718451953125},
	{"Ounce", "oz", 0.028349523125},
	{"Pound", "lb", 0.45359237},
	{"Stone", "st", 6.35029318},
	{"Quarter", "qr", 12.70058636},
	{"Cental", "ctl", 45.359237},
	{"Hundredweight", "cwt", 50.80234544},
	{"Ton", "ton", 1016.0469088},
	{"Pennyweight", "dwt", 0.00155517384},
	{"Scruple", "s.ap", 0.0012959782},
	{"Apothecaries Drachm", "dr.ap", 0.0038879346},
	{"Apothecaries Ounce", "oz.ap", 0.0311034768},
	{"Slug", "slug", 14.59390293720636482939632545931758530184},
}

// Name returns the unit's name, e.g. "Kilogram".
// The result for an invalid MassUnit is undefined.
func (this MassUnit) Name() string {
	if this.Validate() != nil {
		return ""
	}

	return massUnitInfo[this].name
}

// Kilograms returns how many kilograms one of this unit is.
// The result for an invalid MassUnit is undefined.
func (this MassUnit) Kilograms() float64 {
	if this.Validate() != nil {
		return 0
	}

	return massUnitInfo[this].kilograms
}

// String returns the unit's symbol, e.g. "kg", or a placeholder such as
// "MassUnit(0)" for an invalid value.
func (this MassUnit) String() string {
	if this.Validate() != nil {
		return "MassUnit(" + strconv.Itoa(int(this)) + ")"
	}

	return massUnitInfo[this].symbol
}

// IsZero reports whether the MassUnit is the zero value.
func (this MassUnit) IsZero() bool {
	return this == ZeroMassUnit
}

// Validate returns an error wrapping ErrInvalidMassUnit if the MassUnit is
// not one of MassUnits.
func (this MassUnit) Validate() error {
	if this < Microgram || this > Slug {
		return errInvalidMassUnitFn("%d is not a mass unit", int(this))
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler, so the MassUnit serializes
// as its symbol. It returns the validation error for an invalid MassUnit.
func (this MassUnit) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *MassUnit) UnmarshalText(b []byte) error {
	u, err := ParseMassUnit(string(b))

	if err != nil {
		return err
	}

	*this = u
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the MassUnit as a JSON
// string. It returns the validation error for an invalid MassUnit.
func (this MassUnit) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string
// containing a unit symbol or name. A JSON null leaves the MassUnit
// unchanged.
func (this *MassUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidMassUnitFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseMassUnit returns the MassUnit with symbol or name s. Symbols match
// exactly ("mg" is a milligram); names ignore case ("kilogram").
// It returns an error wrapping ErrInvalidMassUnit for anything else.
func ParseMassUnit(s string) (MassUnit, error) {
	for _, u := range MassUnits {
		if s == massUnitInfo[u].symbol {
			return u, nil
		}
	}

	for _, u := range MassUnits {
		if strings.EqualFold(s, massUnitInfo[u].name) {
			return u, nil
		}
	}

	return ZeroMassUnit, errInvalidMassUnitFn("%q", s)
}

// MustParseMassUnit is like ParseMassUnit but panics if s is not a unit of
// mass.
func MustParseMassUnit(s string) MassUnit {
	u, err := ParseMassUnit(s)

	if err != nil {
		panic(err)
	}

	return u
}
