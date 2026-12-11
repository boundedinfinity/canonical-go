package area

import (
	"encoding/json"
	"math"
	"math/big"
	"strconv"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ieee/ieee-260-1"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	uk "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/uk-weights-and-measures-act-1985"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	areaUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidAreaUnit is wrapped by every AreaUnit validation error.
	ErrInvalidAreaUnit = errorer.New("invalid area unit")
	ErrUnitSize        = errorer.New("si-value and si-ratio disagree")

	errAreaUnitIdFn          = errorer.Func(ErrInvalidAreaUnit, id.ErrInvalid)
	errAreaUnitNameFn        = errorer.Func(ErrInvalidAreaUnit, ErrName)
	errAreaUnitDescriptionFn = errorer.Func(ErrInvalidAreaUnit, ErrDescription)
	errAreaUnitIEEE2601Fn    = errorer.Func(ErrInvalidAreaUnit, ErrIEEE2601)
	errAreaUnitNISTFn        = errorer.Func(ErrInvalidAreaUnit, ErrNISTHandbook44)
	errAreaUnitUKFn          = errorer.Func(ErrInvalidAreaUnit, ErrUKWeightsAndMeasuresAct1985)
	errAreaUnitUCUMFn        = errorer.Func(ErrInvalidAreaUnit, ErrUCUM)
	errAreaUnitRequiredFn    = errorer.Func(ErrInvalidAreaUnit, ErrRequired)
	errAreaUnitSizeFn        = errorer.Func(ErrInvalidAreaUnit, ErrUnitSize)
)

// AreaUnit is a unit that area is measured in, such as square metre or acre,
// independent of any one standard. It links to the entry for it in each
// standard that defines it. The linked records are not owned.
type AreaUnit struct {
	Id                      id.ID                                            `json:"id"`
	Name                    optioner.Option[string]                          `json:"name,omitzero"`
	Description             optioner.Option[description.Description]         `json:"description,omitzero"`
	IEEE                    optioner.Option[ieee_260_1.IEEE2601]             `json:"ieee-260-1,omitzero"`
	NIST                    optioner.Option[nist_handbook_44.NISTHandbook44] `json:"nist-handbook-44,omitzero"`
	UKWeightsAndMeasuresAct optioner.Option[uk.UKWeightsAndMeasuresAct1985]  `json:"uk-weights-and-measures-act-1985,omitzero"`
	UCUM                    optioner.Option[ucum.UCUM]                       `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidAreaUnit and the field's sentinel. At least one
// field must be present. When two or more of NIST Handbook 44,
// UK Weights and Measures Act 1985 and UCUM are present, they must give
// the same size in square metres. Lengths are counted in characters
// (runes), not bytes.
func (this AreaUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errAreaUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.NIST.Empty() && this.UKWeightsAndMeasuresAct.Empty() && this.UCUM.Empty() {
		errs = append(errs, errAreaUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := areaUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errAreaUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errAreaUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errAreaUnitIEEE2601Fn("%w", err))
		}
	}

	if this.NIST.Defined() {
		if err := this.NIST.Get().Validate(); err != nil {
			errs = append(errs, errAreaUnitNISTFn("%w", err))
		}
	}

	if this.UKWeightsAndMeasuresAct.Defined() {
		if err := this.UKWeightsAndMeasuresAct.Get().Validate(); err != nil {
			errs = append(errs, errAreaUnitUKFn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errAreaUnitUCUMFn("%w", err))
		}
	}

	if this.NIST.Defined() && this.UKWeightsAndMeasuresAct.Defined() &&
		!sameSize(
			this.NIST.Get().SIValue, this.NIST.Get().SIRatio,
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
		) {
		errs = append(errs, errAreaUnitSizeFn("nist-handbook-44 and uk-weights-and-measures-act-1985 give different sizes"))
	}

	if this.NIST.Defined() && this.UCUM.Defined() &&
		!sameSize(this.NIST.Get().SIValue, this.NIST.Get().SIRatio, this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio) {
		errs = append(errs, errAreaUnitSizeFn("nist-handbook-44 and ucum give different sizes"))
	}

	if this.UKWeightsAndMeasuresAct.Defined() && this.UCUM.Defined() &&
		!sameSize(
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
			this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio,
		) {
		errs = append(errs, errAreaUnitSizeFn("uk-weights-and-measures-act-1985 and ucum give different sizes"))
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then the
// first NIST Handbook 44 abbreviation. It reports false when the unit has
// none, and so can't be written in the Area form.
func (this AreaUnit) Symbol() (string, bool) {
	if this.IEEE.Defined() && this.IEEE.Get().Symbol != "" {
		return this.IEEE.Get().Symbol, true
	}

	if this.NIST.Defined() && this.NIST.Get().Abbreviations.Defined() && len(this.NIST.Get().Abbreviations.Get()) > 0 {
		return this.NIST.Get().Abbreviations.Get()[0], true
	}

	return "", false
}

// SquareMetres returns the size of one unit in square metres, as an exact
// fraction: the NIST Handbook 44 size, then the UK Weights and Measures Act
// 1985 size, then the UCUM size. It reports false when none is present.
func (this AreaUnit) SquareMetres() (*big.Rat, bool) {
	switch {
	case this.NIST.Defined():
		return ratOf(this.NIST.Get().SIValue, this.NIST.Get().SIRatio)
	case this.UKWeightsAndMeasuresAct.Defined():
		return ratOf(this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio)
	case this.UCUM.Defined():
		return ratOf(this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio)
	}

	return nil, false
}

// MarshalJSON implements json.Marshaler.
func (this AreaUnit) MarshalJSON() ([]byte, error) {
	type alias AreaUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AreaUnit. The receiver is unchanged on error or JSON null.
func (this *AreaUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AreaUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := AreaUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewAreaUnit returns a validated AreaUnit with a new ID. Pass
// optioner.None for any part that is not present.
func NewAreaUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) (AreaUnit, error) {
	unit := AreaUnit{
		Id:                      id.Random(),
		Name:                    name,
		Description:             desc,
		IEEE:                    ieee,
		NIST:                    nist,
		UKWeightsAndMeasuresAct: ukUnit,
		UCUM:                    ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return AreaUnit{}, err
	}

	return unit, nil
}

// MustNewAreaUnit is like NewAreaUnit but panics if the AreaUnit is
// invalid.
func MustNewAreaUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) AreaUnit {
	unit, err := NewAreaUnit(name, desc, ieee, nist, ukUnit, ucumUnit)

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

// AreaUnits holds every area unit of NIST Handbook 44 and UCUM, so
// ParseArea can find a unit by its symbol. Each row gets a new ID.
var AreaUnits = buildAreaUnits()

func buildAreaUnits() []AreaUnit {
	var units []AreaUnit

	for _, nist := range nist_handbook_44.NISTHandbook44s {
		if nist.Quantity != "area" {
			continue
		}

		unit := AreaUnit{Id: id.Random(), NIST: optioner.Some(nist)}

		if symbol, ok := unit.Symbol(); ok {
			if _, exists := findUnitBySymbol(units, symbol); exists {
				continue
			}
		}

		units = append(units, unit)
	}

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "area" {
			continue
		}

		unit := AreaUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)}

		if symbol, ok := unit.Symbol(); ok {
			if _, exists := findUnitBySymbol(units, symbol); exists {
				continue
			}
		}

		units = append(units, unit)
	}

	return units
}

func findUnitBySymbol(units []AreaUnit, symbol string) (AreaUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return AreaUnit{}, false
}

// squareMetresF returns the size in square metres as a float, for Convert.
// It reports false when the size isn't known.
func (this AreaUnit) squareMetresF() (float64, bool) {
	rat, ok := this.SquareMetres()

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
