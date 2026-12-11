package voltage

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
	voltageUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidVoltageUnit is wrapped by every VoltageUnit validation error.
	ErrInvalidVoltageUnit = errorer.New("invalid voltage unit")

	errVoltageUnitIdFn          = errorer.Func(ErrInvalidVoltageUnit, id.ErrInvalid)
	errVoltageUnitNameFn        = errorer.Func(ErrInvalidVoltageUnit, ErrName)
	errVoltageUnitDescriptionFn = errorer.Func(ErrInvalidVoltageUnit, ErrDescription)
	errVoltageUnitIEEE2601Fn    = errorer.Func(ErrInvalidVoltageUnit, ErrIEEE2601)
	errVoltageUnitUCUMFn        = errorer.Func(ErrInvalidVoltageUnit, ErrUCUM)
	errVoltageUnitRequiredFn    = errorer.Func(ErrInvalidVoltageUnit, ErrRequired)
)

// VoltageUnit is a unit that voltage is measured in, such as volt or kilovolt,
// independent of any one standard. It links to the entry for it in each
// standard that defines it. The linked records are not owned.
type VoltageUnit struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee_260_1.IEEE2601]     `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidVoltageUnit and the field's sentinel. At least one
// field must be present. Lengths are counted in characters
// (runes), not bytes.
func (this VoltageUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errVoltageUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.UCUM.Empty() {
		errs = append(errs, errVoltageUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := voltageUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errVoltageUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errVoltageUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errVoltageUnitIEEE2601Fn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errVoltageUnitUCUMFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then
// the UCUM print symbol, then the UCUM code when the print symbol is missing.
// The Greek mu UCUM prints is written as the micro sign the Voltage form
// requires. It reports false when the unit has none, and so can't be written
// in the Voltage form.
func (this VoltageUnit) Symbol() (string, bool) {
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

// Volts returns the size of one unit in volts, as an
// exact fraction: the UCUM size. It reports false when the size isn't known.
func (this VoltageUnit) Volts() (*big.Rat, bool) {
	if this.UCUM.Defined() {
		return ratOf(this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio)
	}

	return nil, false
}

// MarshalJSON implements json.Marshaler.
func (this VoltageUnit) MarshalJSON() ([]byte, error) {
	type alias VoltageUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// VoltageUnit. The receiver is unchanged on error or JSON null.
func (this *VoltageUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias VoltageUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := VoltageUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewVoltageUnit returns a validated VoltageUnit with a new ID. Pass
// optioner.None for any part that is not present.
func NewVoltageUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) (VoltageUnit, error) {
	unit := VoltageUnit{
		Id:          id.Random(),
		Name:        name,
		Description: desc,
		IEEE:        ieee,
		UCUM:        ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return VoltageUnit{}, err
	}

	return unit, nil
}

// MustNewVoltageUnit is like NewVoltageUnit but panics if the VoltageUnit is
// invalid.
func MustNewVoltageUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) VoltageUnit {
	unit, err := NewVoltageUnit(name, desc, ieee, ucumUnit)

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

// normalizeSymbol rewrites the Greek mu UCUM prints to the micro sign the
// @TYPE@ form requires.
func normalizeSymbol(s string) string {
	return strings.ReplaceAll(s, "μ", "µ")
}

// VoltageUnits holds every voltage unit of NIST Handbook 44 and UCUM, so
// ParseVoltage can find a unit by its symbol. Each row gets a new ID.
var VoltageUnits = buildVoltageUnits()

func buildVoltageUnits() []VoltageUnit {
	var units []VoltageUnit

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "voltage" {
			continue
		}

		unit := VoltageUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)}

		if symbol, ok := unit.Symbol(); ok {
			if _, exists := findUnitBySymbol(units, symbol); exists {
				continue
			}
		}

		units = append(units, unit)
	}

	return units
}

func findUnitBySymbol(units []VoltageUnit, symbol string) (VoltageUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return VoltageUnit{}, false
}

// voltsF returns the size in volts as a float, for Convert.
// It reports false when the size isn't known.
func (this VoltageUnit) voltsF() (float64, bool) {
	rat, ok := this.Volts()

	if !ok {
		return 0, false
	}

	value, _ := rat.Float64()

	return value, true
}

// finite reports whether the amount is a finite number.
func finite(amount float64) bool {
	return !math.IsNaN(amount) && !math.IsInf(amount, 0)
}
