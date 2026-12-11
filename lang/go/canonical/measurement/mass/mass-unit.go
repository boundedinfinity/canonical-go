// Package mass implements the Mass and MassUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/mass/mass.md
package mass

import (
	"encoding/json"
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
	massUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidMassUnit is wrapped by every MassUnit validation error.
	ErrInvalidMassUnit = errorer.New("invalid mass unit")
	ErrUnitSize        = errorer.New("si-value and si-ratio disagree")

	errMassUnitIdFn          = errorer.Func(ErrInvalidMassUnit, id.ErrInvalid)
	errMassUnitNameFn        = errorer.Func(ErrInvalidMassUnit, ErrName)
	errMassUnitDescriptionFn = errorer.Func(ErrInvalidMassUnit, ErrDescription)
	errMassUnitIEEE2601Fn    = errorer.Func(ErrInvalidMassUnit, ErrIEEE2601)
	errMassUnitNISTFn        = errorer.Func(ErrInvalidMassUnit, ErrNISTHandbook44)
	errMassUnitUKFn          = errorer.Func(ErrInvalidMassUnit, ErrUKWeightsAndMeasuresAct1985)
	errMassUnitUCUMFn        = errorer.Func(ErrInvalidMassUnit, ErrUCUM)
	errMassUnitRequiredFn    = errorer.Func(ErrInvalidMassUnit, ErrRequired)
	errMassUnitSizeFn        = errorer.Func(ErrInvalidMassUnit, ErrUnitSize)
)

// MassUnit is a unit that mass is measured in, such as the kilogram or the
// pound, independent of any one standard. It links to the entry for it in each
// standard that defines it. The linked records are not owned.
type MassUnit struct {
	Id                      id.ID                                            `json:"id"`
	Name                    optioner.Option[string]                          `json:"name,omitzero"`
	Description             optioner.Option[description.Description]         `json:"description,omitzero"`
	IEEE                    optioner.Option[ieee_260_1.IEEE2601]             `json:"ieee-260-1,omitzero"`
	NIST                    optioner.Option[nist_handbook_44.NISTHandbook44] `json:"nist-handbook-44,omitzero"`
	UKWeightsAndMeasuresAct optioner.Option[uk.UKWeightsAndMeasuresAct1985]  `json:"uk-weights-and-measures-act-1985,omitzero"`
	UCUM                    optioner.Option[ucum.UCUM]                       `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidMassUnit and the field's sentinel. At least one field
// must be present. When two or more of NIST Handbook 44, UK Weights and
// Measures Act 1985 and UCUM are present, they must give the same size in
// kilograms. Lengths are counted in characters (runes), not bytes.
func (this MassUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errMassUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.NIST.Empty() && this.UKWeightsAndMeasuresAct.Empty() && this.UCUM.Empty() {
		errs = append(errs, errMassUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := massUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errMassUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errMassUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errMassUnitIEEE2601Fn("%w", err))
		}
	}

	if this.NIST.Defined() {
		if err := this.NIST.Get().Validate(); err != nil {
			errs = append(errs, errMassUnitNISTFn("%w", err))
		}
	}

	if this.UKWeightsAndMeasuresAct.Defined() {
		if err := this.UKWeightsAndMeasuresAct.Get().Validate(); err != nil {
			errs = append(errs, errMassUnitUKFn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errMassUnitUCUMFn("%w", err))
		}
	}

	if this.NIST.Defined() && this.UKWeightsAndMeasuresAct.Defined() &&
		!sameSize(
			this.NIST.Get().SIValue, this.NIST.Get().SIRatio,
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
		) {
		errs = append(errs, errMassUnitSizeFn("nist-handbook-44 and uk-weights-and-measures-act-1985 give different sizes"))
	}

	if this.NIST.Defined() && this.UCUM.Defined() &&
		!sameSize(this.NIST.Get().SIValue, this.NIST.Get().SIRatio, this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio) {
		errs = append(errs, errMassUnitSizeFn("nist-handbook-44 and ucum give different sizes"))
	}

	if this.UKWeightsAndMeasuresAct.Defined() && this.UCUM.Defined() &&
		!sameSize(
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
			this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio,
		) {
		errs = append(errs, errMassUnitSizeFn("uk-weights-and-measures-act-1985 and ucum give different sizes"))
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then the
// first NIST Handbook 44 abbreviation, then the UCUM print symbol. It reports
// false when the unit has none, and so can't be written in the Mass form.
func (this MassUnit) Symbol() (string, bool) {
	if this.IEEE.Defined() && this.IEEE.Get().Symbol != "" {
		return this.IEEE.Get().Symbol, true
	}

	if this.NIST.Defined() && this.NIST.Get().Abbreviations.Defined() && len(this.NIST.Get().Abbreviations.Get()) > 0 {
		return this.NIST.Get().Abbreviations.Get()[0], true
	}

	if this.UCUM.Defined() && this.UCUM.Get().PrintSymbol.Defined() {
		return this.UCUM.Get().PrintSymbol.Get(), true
	}

	return "", false
}

// Kilograms returns how many kilograms one unit equals, as an exact fraction:
// the NIST Handbook 44 size, then the UK Weights and Measures Act 1985 size,
// then the UCUM size. It reports false when none is present.
func (this MassUnit) Kilograms() (*big.Rat, bool) {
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
func (this MassUnit) MarshalJSON() ([]byte, error) {
	type alias MassUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// MassUnit. The receiver is unchanged on error or JSON null.
func (this *MassUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MassUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := MassUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewMassUnit returns a validated MassUnit with a new ID. Pass optioner.None
// for any part that is not present.
func NewMassUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) (MassUnit, error) {
	unit := MassUnit{
		Id:                      id.Random(),
		Name:                    name,
		Description:             desc,
		IEEE:                    ieee,
		NIST:                    nist,
		UKWeightsAndMeasuresAct: ukUnit,
		UCUM:                    ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return MassUnit{}, err
	}

	return unit, nil
}

// MustNewMassUnit is like NewMassUnit but panics if the MassUnit is invalid.
func MustNewMassUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) MassUnit {
	unit, err := NewMassUnit(name, desc, ieee, nist, ukUnit, ucumUnit)

	if err != nil {
		panic(err)
	}

	return unit
}

// ratOf returns the size as an exact fraction.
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

// sameSize reports whether two units' SI values or ratios describe the same
// size. A unit without a size is never equal.
func sameSize(aValue optioner.Option[float64], aRatio optioner.Option[string], bValue optioner.Option[float64], bRatio optioner.Option[string]) bool {
	a, aok := ratOf(aValue, aRatio)
	b, bok := ratOf(bValue, bRatio)

	return aok && bok && a.Cmp(b) == 0
}

// MassUnits holds one entry for every mass unit in NIST Handbook 44 and UCUM,
// so lengths can be parsed and converted by symbol.
var MassUnits = buildMassUnits()

func buildMassUnits() []MassUnit {
	var units []MassUnit

	for _, nist := range nist_handbook_44.NISTHandbook44s {
		if nist.Quantity != "mass" {
			continue
		}

		units = append(units, MassUnit{Id: id.Random(), NIST: optioner.Some(nist)})
	}

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "mass" {
			continue
		}

		symbol := ""

		if ucumUnit.PrintSymbol.Defined() {
			symbol = ucumUnit.PrintSymbol.Get()
		}

		if _, ok := findMassUnitBySymbol(units, symbol); ok {
			continue
		}

		units = append(units, MassUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)})
	}

	return units
}

func findMassUnitBySymbol(units []MassUnit, symbol string) (MassUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return MassUnit{}, false
}

// kilogramsF returns the size in kilograms as a float, for Convert.
func (this MassUnit) kilogramsF() (float64, bool) {
	rat, ok := this.Kilograms()

	if !ok {
		return 0, false
	}

	value, _ := rat.Float64()

	return value, true
}
