package electric_current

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
	electricCurrentUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidElectricCurrentUnit is wrapped by every ElectricCurrentUnit validation error.
	ErrInvalidElectricCurrentUnit = errorer.New("invalid electric current unit")

	errElectricCurrentUnitIdFn          = errorer.Func(ErrInvalidElectricCurrentUnit, id.ErrInvalid)
	errElectricCurrentUnitNameFn        = errorer.Func(ErrInvalidElectricCurrentUnit, ErrName)
	errElectricCurrentUnitDescriptionFn = errorer.Func(ErrInvalidElectricCurrentUnit, ErrDescription)
	errElectricCurrentUnitIEEE2601Fn    = errorer.Func(ErrInvalidElectricCurrentUnit, ErrIEEE2601)
	errElectricCurrentUnitUCUMFn        = errorer.Func(ErrInvalidElectricCurrentUnit, ErrUCUM)
	errElectricCurrentUnitRequiredFn    = errorer.Func(ErrInvalidElectricCurrentUnit, ErrRequired)
)

// ElectricCurrentUnit is a unit that current is measured in, such as volt or kilovolt,
// independent of any one standard. It links to the entry for it in each
// standard that defines it. The linked records are not owned.
type ElectricCurrentUnit struct {
	Id          id.ID                                    `json:"id"`
	Name        optioner.Option[string]                  `json:"name,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	IEEE        optioner.Option[ieee_260_1.IEEE2601]     `json:"ieee-260-1,omitzero"`
	UCUM        optioner.Option[ucum.UCUM]               `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidElectricCurrentUnit and the field's sentinel. At least one
// field must be present. Lengths are counted in characters
// (runes), not bytes.
func (this ElectricCurrentUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errElectricCurrentUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.UCUM.Empty() {
		errs = append(errs, errElectricCurrentUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := electricCurrentUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errElectricCurrentUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errElectricCurrentUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errElectricCurrentUnitIEEE2601Fn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errElectricCurrentUnitUCUMFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then
// the UCUM print symbol, then the UCUM code when the print symbol is missing.
// The Greek mu UCUM prints is written as the micro sign the ElectricCurrent form
// requires. It reports false when the unit has none, and so can't be written
// in the ElectricCurrent form.
func (this ElectricCurrentUnit) Symbol() (string, bool) {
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

// Volts returns the size of one unit in amperes, as an
// exact fraction: the UCUM size. It reports false when the size isn't known.
func (this ElectricCurrentUnit) Amperes() (*big.Rat, bool) {
	if this.UCUM.Defined() {
		return ratOf(this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio)
	}

	return nil, false
}

// MarshalJSON implements json.Marshaler.
func (this ElectricCurrentUnit) MarshalJSON() ([]byte, error) {
	type alias ElectricCurrentUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ElectricCurrentUnit. The receiver is unchanged on error or JSON null.
func (this *ElectricCurrentUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ElectricCurrentUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := ElectricCurrentUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewElectricCurrentUnit returns a validated ElectricCurrentUnit with a new ID. Pass
// optioner.None for any part that is not present.
func NewElectricCurrentUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) (ElectricCurrentUnit, error) {
	unit := ElectricCurrentUnit{
		Id:          id.Random(),
		Name:        name,
		Description: desc,
		IEEE:        ieee,
		UCUM:        ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return ElectricCurrentUnit{}, err
	}

	return unit, nil
}

// MustNewElectricCurrentUnit is like NewElectricCurrentUnit but panics if the ElectricCurrentUnit is
// invalid.
func MustNewElectricCurrentUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	ucumUnit optioner.Option[ucum.UCUM],
) ElectricCurrentUnit {
	unit, err := NewElectricCurrentUnit(name, desc, ieee, ucumUnit)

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

// ElectricCurrentUnits holds every electric current unit of NIST Handbook 44 and UCUM, so
// ParseElectricCurrent can find a unit by its symbol. Each row gets a new ID.
var ElectricCurrentUnits = buildElectricCurrentUnits()

func buildElectricCurrentUnits() []ElectricCurrentUnit {
	var units []ElectricCurrentUnit

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "electric-current" {
			continue
		}

		unit := ElectricCurrentUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)}

		if symbol, ok := unit.Symbol(); ok {
			if _, exists := findUnitBySymbol(units, symbol); exists {
				continue
			}
		}

		units = append(units, unit)
	}

	return units
}

func findUnitBySymbol(units []ElectricCurrentUnit, symbol string) (ElectricCurrentUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return ElectricCurrentUnit{}, false
}

// voltsF returns the size in amperes as a float, for Convert.
// It reports false when the size isn't known.
func (this ElectricCurrentUnit) voltsF() (float64, bool) {
	rat, ok := this.Amperes()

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
