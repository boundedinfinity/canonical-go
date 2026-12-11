// Package length implements the Length and LengthUnit entities.
//
// Source of truth: canonical-entities/docs/measurement/length/length.md
package length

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
	lengthUnitNameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidLengthUnit is wrapped by every LengthUnit validation error.
	ErrInvalidLengthUnit = errorer.New("invalid length unit")
	ErrUnitSize          = errorer.New("si-value and si-ratio disagree")

	errUnitIdFn          = errorer.Func(ErrInvalidLengthUnit, id.ErrInvalid)
	errUnitNameFn        = errorer.Func(ErrInvalidLengthUnit, ErrName)
	errUnitDescriptionFn = errorer.Func(ErrInvalidLengthUnit, ErrDescription)
	errUnitIEEE2601Fn    = errorer.Func(ErrInvalidLengthUnit, ErrIEEE2601)
	errUnitNISTFn        = errorer.Func(ErrInvalidLengthUnit, ErrNISTHandbook44)
	errUnitUKFn          = errorer.Func(ErrInvalidLengthUnit, ErrUKWeightsAndMeasuresAct1985)
	errUnitUCUMFn        = errorer.Func(ErrInvalidLengthUnit, ErrUCUM)
	errUnitRequiredFn    = errorer.Func(ErrInvalidLengthUnit, ErrRequired)
	errUnitSizeFn        = errorer.Func(ErrInvalidLengthUnit, ErrUnitSize)
)

// LengthUnit is a unit that length is measured in, such as the metre or the
// foot, independent of any one standard. It links to the entry for it in each
// standard that has one. The linked records are not owned.
type LengthUnit struct {
	Id                      id.ID                                            `json:"id"`
	Name                    optioner.Option[string]                          `json:"name,omitzero"`
	Description             optioner.Option[description.Description]         `json:"description,omitzero"`
	IEEE                    optioner.Option[ieee_260_1.IEEE2601]             `json:"ieee-260-1,omitzero"`
	NIST                    optioner.Option[nist_handbook_44.NISTHandbook44] `json:"nist-handbook-44,omitzero"`
	UKWeightsAndMeasuresAct optioner.Option[uk.UKWeightsAndMeasuresAct1985]  `json:"uk-weights-and-measures-act-1985,omitzero"`
	UCUM                    optioner.Option[ucum.UCUM]                       `json:"ucum,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidLengthUnit and the field's sentinel. At least one
// field must be present. When two or more of NIST Handbook 44, UK Weights and
// Measures Act 1985 and UCUM are present, they must give the same size in
// metres. Lengths are counted in characters (runes), not bytes.
func (this LengthUnit) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errUnitIdFn("%w", err))
	}

	if this.Name.Empty() && this.Description.Empty() && this.IEEE.Empty() && this.NIST.Empty() && this.UKWeightsAndMeasuresAct.Empty() && this.UCUM.Empty() {
		errs = append(errs, errUnitRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := lengthUnitNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errUnitNameFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errUnitDescriptionFn("%w", err))
		}
	}

	if this.IEEE.Defined() {
		if err := this.IEEE.Get().Validate(); err != nil {
			errs = append(errs, errUnitIEEE2601Fn("%w", err))
		}
	}

	if this.NIST.Defined() {
		if err := this.NIST.Get().Validate(); err != nil {
			errs = append(errs, errUnitNISTFn("%w", err))
		}
	}

	if this.UKWeightsAndMeasuresAct.Defined() {
		if err := this.UKWeightsAndMeasuresAct.Get().Validate(); err != nil {
			errs = append(errs, errUnitUKFn("%w", err))
		}
	}

	if this.UCUM.Defined() {
		if err := this.UCUM.Get().Validate(); err != nil {
			errs = append(errs, errUnitUCUMFn("%w", err))
		}
	}

	if this.NIST.Defined() && this.UKWeightsAndMeasuresAct.Defined() &&
		!sameSize(
			this.NIST.Get().SIValue, this.NIST.Get().SIRatio,
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
		) {
		errs = append(errs, errUnitSizeFn("nist-handbook-44 and uk-weights-and-measures-act-1985 give different sizes"))
	}

	if this.NIST.Defined() && this.UCUM.Defined() &&
		!sameSize(this.NIST.Get().SIValue, this.NIST.Get().SIRatio, this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio) {
		errs = append(errs, errUnitSizeFn("nist-handbook-44 and ucum give different sizes"))
	}

	if this.UKWeightsAndMeasuresAct.Defined() && this.UCUM.Defined() &&
		!sameSize(
			this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio,
			this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio,
		) {
		errs = append(errs, errUnitSizeFn("uk-weights-and-measures-act-1985 and ucum give different sizes"))
	}

	return errorer.Join(errs...)
}

// Symbol returns the unit's standard symbol: the IEEE 260.1 symbol, then the
// first NIST Handbook 44 abbreviation, then the UCUM print symbol. It reports
// false when the unit has none, and so can't be written in the Length form.
func (this LengthUnit) Symbol() (string, bool) {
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

// Metres returns how many metres one unit equals, as an exact fraction: the
// NIST Handbook 44 size, then the UK Weights and Measures Act 1985 size, then
// the UCUM size. It reports false when none is present, or when the size is a
// multiple of π.
func (this LengthUnit) Metres() (*big.Rat, bool) {
	switch {
	case this.NIST.Defined():
		return ratOf(this.NIST.Get().SIValue, this.NIST.Get().SIRatio, optioner.None[bool]())
	case this.UKWeightsAndMeasuresAct.Defined():
		return ratOf(this.UKWeightsAndMeasuresAct.Get().SIValue, this.UKWeightsAndMeasuresAct.Get().SIRatio, optioner.None[bool]())
	case this.UCUM.Defined():
		return ratOf(this.UCUM.Get().SIValue, this.UCUM.Get().SIRatio, this.UCUM.Get().PiMultiple)
	}

	return nil, false
}

// MarshalJSON implements json.Marshaler.
func (this LengthUnit) MarshalJSON() ([]byte, error) {
	type alias LengthUnit
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LengthUnit. The receiver is unchanged on error or JSON null.
func (this *LengthUnit) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LengthUnit
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := LengthUnit(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewLengthUnit returns a validated LengthUnit with a new ID. Pass
// optioner.None for any part that is not present.
func NewLengthUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) (LengthUnit, error) {
	unit := LengthUnit{
		Id:                      id.Random(),
		Name:                    name,
		Description:             desc,
		IEEE:                    ieee,
		NIST:                    nist,
		UKWeightsAndMeasuresAct: ukUnit,
		UCUM:                    ucumUnit,
	}

	if err := unit.Validate(); err != nil {
		return LengthUnit{}, err
	}

	return unit, nil
}

// MustNewLengthUnit is like NewLengthUnit but panics if the LengthUnit is
// invalid.
func MustNewLengthUnit(
	name optioner.Option[string],
	desc optioner.Option[description.Description],
	ieee optioner.Option[ieee_260_1.IEEE2601],
	nist optioner.Option[nist_handbook_44.NISTHandbook44],
	ukUnit optioner.Option[uk.UKWeightsAndMeasuresAct1985],
	ucumUnit optioner.Option[ucum.UCUM],
) LengthUnit {
	unit, err := NewLengthUnit(name, desc, ieee, nist, ukUnit, ucumUnit)

	if err != nil {
		panic(err)
	}

	return unit
}

// ratOf returns the size as an exact fraction. A multiple of π can't be
// written as a fraction, so it reports false.
func ratOf(value optioner.Option[float64], ratio optioner.Option[string], piMultiple optioner.Option[bool]) (*big.Rat, bool) {
	if piMultiple.Defined() && piMultiple.Get() {
		return nil, false
	}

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
	a, aok := ratOf(aValue, aRatio, optioner.None[bool]())
	b, bok := ratOf(bValue, bRatio, optioner.None[bool]())

	return aok && bok && a.Cmp(b) == 0
}

// lengthUnitInfo is the shape LengthUnits is built from: each length unit of
// NIST Handbook 44 and UCUM, so the units can be found by symbol.
var LengthUnits = buildLengthUnits()

func buildLengthUnits() []LengthUnit {
	var units []LengthUnit

	for _, nist := range nist_handbook_44.NISTHandbook44s {
		if nist.Quantity != "length" {
			continue
		}

		units = append(units, LengthUnit{Id: id.Random(), NIST: optioner.Some(nist)})
	}

	for _, ucumUnit := range ucum.UCUMs {
		if ucumUnit.Quantity != "length" {
			continue
		}

		if unit, ok := findUnitBySymbol(units, printSymbol(ucumUnit)); ok {
			_ = unit
			continue
		}

		units = append(units, LengthUnit{Id: id.Random(), UCUM: optioner.Some(ucumUnit)})
	}

	return units
}

func findUnitBySymbol(units []LengthUnit, symbol string) (LengthUnit, bool) {
	for _, unit := range units {
		if s, ok := unit.Symbol(); ok && s == symbol {
			return unit, true
		}
	}

	return LengthUnit{}, false
}

func printSymbol(u ucum.UCUM) string {
	if u.PrintSymbol.Defined() {
		return u.PrintSymbol.Get()
	}

	return ""
}

// metresF returns the size in metres as a float, for Convert. It reports false
// when the size isn't known.
func (this LengthUnit) metresF() (float64, bool) {
	rat, ok := this.Metres()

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
