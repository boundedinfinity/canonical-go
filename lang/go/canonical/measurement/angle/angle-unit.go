package angle

import (
	"encoding/json"
	"math"
	"math/big"
	"strconv"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	angleUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidAngleUnit is wrapped by every AngleUnit validation error.
	ErrInvalidAngleUnit = errorer.New("invalid angle unit")

	errAngleUnitIdFn          = errorer.Func(ErrInvalidAngleUnit, id.ErrInvalid)
	errAngleUnitNameFn        = errorer.Func(ErrInvalidAngleUnit, ErrName)
	errAngleUnitDescriptionFn = errorer.Func(ErrInvalidAngleUnit, ErrDescription)
	errAngleUnitIEEE2601Fn    = errorer.Func(ErrInvalidAngleUnit, ErrIEEE2601)
	errAngleUnitUCUMFn        = errorer.Func(ErrInvalidAngleUnit, ErrUCUM)
	errAngleUnitRequiredFn    = errorer.Func(ErrInvalidAngleUnit, ErrRequired)
)

// AngleUnit is a unit that angle is measured in, such as degree or radian,
// independent of any one standard. It links to the entry for it in each
// standard that defines it. The linked records are not owned.
type AngleUnit struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee_260_1.IEEE2601]     `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidAngleUnit and the field's sentinel. At least one
// field must be present. Lengths are counted in characters
// (runes), not bytes.
func (this AngleUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errAngleUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.UCUM.Empty() {
		errs = append(errs, errAngleUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := angleUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errAngleUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errAngleUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errAngleUnitIEEE2601Fn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errAngleUnitUCUMFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then
// the UCUM print symbol, then the UCUM code when the print symbol is missing,
// as for the gon. The Greek mu and the ASCII quotes UCUM prints are written
// as the micro sign, prime and double prime the Angle form requires. It
// reports false when the unit has none, and so can't be written in this form.
func (this AngleUnit) Symbol() (string, bool) {
	if this.IEEE.Defined() && this.IEEE.Get().Symbol != "" {
		return this.IEEE.Get().Symbol, true
	}

	if this.UCUM.Defined() {
		if this.UCUM.Get().PrintSymbol.Defined() {
			return normalizeSymbol(this.UCUM.Get().PrintSymbol.Get()), true
		}

		return normalizeSymbol(this.UCUM.Get().Code), true
	}

	return "", false
}

// normalizeSymbol rewrites the characters UCUM prints differently from the
// Angle form: the Greek mu becomes the micro sign, and the ASCII quotes become
// the prime and double prime.
func normalizeSymbol(s string) string {
	s = strings.ReplaceAll(s, "μ", "µ")

	switch s {
	case "'":
		return "′"
	case "''":
		return "″"
	}

	return s
}

// Radians returns how many radians one unit equals: the UCUM size, times π
// where the entry is a multiple of π. It reports false when the size isn't
// known.
func (this AngleUnit) Radians() (float64, bool) {
	factor, pi, ok := this.radians()

	if !ok {
		return 0, false
	}

	value, _ := factor.Float64()

	if pi {
		value *= math.Pi
	}

	return value, true
}

// radians returns the size as an exact fraction and whether π multiplies it,
// so a conversion between two π multiples stays exact.
func (this AngleUnit) radians() (*big.Rat, bool, bool) {
	if !this.UCUM.Defined() {
		return nil, false, false
	}

	pi := this.UCUM.Get().PiMultiple.Defined() && this.UCUM.Get().PiMultiple.Get()
	factor, ok := ratOf(this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio)

	return factor, pi, ok
}

// MarshalJSON implements json.Marshaler.
func (this AngleUnit) MarshalJSON() ([]byte, error) {
	type alias AngleUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AngleUnit. The receiver is unchanged on error or JSON null.
func (this *AngleUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AngleUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := AngleUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewAngleUnit returns a validated AngleUnit with a new ID. Pass
// optioner.None for any part that is not present.
func NewAngleUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) (AngleUnit, error) {
	unit := AngleUnit{
		Id:          id.Random(),
		Name:        name,
		Description: desc,
		IEEE:        ieee,
		UCUM:        ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return AngleUnit{}, err
	}

	return unit, nil
}

// MustNewAngleUnit is like NewAngleUnit but panics if the AngleUnit is
// invalid.
func MustNewAngleUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) AngleUnit {
	unit, err := NewAngleUnit(name, desc, ieee, ucumUnit)

	if err != nil {
		panic(err)
	}

	return unit
}

// ratOf returns the size as an exact fraction, from the SI ratio when present
// and the SI value otherwise. It reports false when neither is present.
func ratOf(value optioner.Option[float64], ratio optioner.Option[string]) (*big.Rat, bool) {
	if ratio.Defined() {
		rat, ok := new(big.Rat).SetString(ratio.Get())
		return rat, ok
	}

	if value.Defined() {
		rat, ok := new(big.Rat).SetString(strconv.FormatFloat(value.Get(), 'f', -1, 64))
		return rat, ok
	}

	return nil, false
}

// sameSize reports whether two units' sizes are the same. A unit without a
// size is never equal.
func sameSize(aValue optioner.Option[float64], aRatio optioner.Option[string], bValue optioner.Option[float64], bRatio optioner.Option[string]) bool {
	a, aok := ratOf(aValue, aRatio)
	b, bok := ratOf(bValue, bRatio)

	return aok && bok && a.Cmp(b) == 0
}

// AngleUnits holds every angle unit of NIST Handbook 44 and UCUM, so
// ParseAngle can find a unit by its symbol. Each row gets a new ID.
var AngleUnits = buildAngleUnits()

func buildAngleUnits() []AngleUnit {
	var units []AngleUnit

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "angle" {
			continue
		}

		unit := AngleUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)}

		if symbol, ok := unit.Symbol(); ok {
			if _, exists := findUnitBySymbol(units, symbol); exists {
				continue
			}
		}

		units = append(units, unit)
	}

	return units
}

func findUnitBySymbol(units []AngleUnit, symbol string) (AngleUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return AngleUnit{}, false
}

// radiansF returns the size in radians as a float, for Convert. It reports
// false when the size isn't known.
func (this AngleUnit) radiansF() (float64, bool) {
	return this.Radians()
}

// finite reports whether the amount is a finite number.
func finite(amount float64) bool {
	return !math.IsNaN(amount) && !math.IsInf(amount, 0)
}
