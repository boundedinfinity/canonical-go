// Package uk_weights_and_measures_act_1985 implements the UKWeightsAndMeasuresAct1985
// data type.
//
// Source of truth: canonical-entities/docs/specifications/uk/uk-weights-and-measures-act-1985.md
package uk_weights_and_measures_act_1985

import (
	"encoding/json"
	"reflect"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	ukNameValidation       = validation.String[string]("name").Min(1).Max(50)
	ukAliasValidation      = validation.String[string]("alias").Min(1).Max(50)
	ukAliasesValidation    = validation.Slice[string]("aliases").Min(1).Each(ukAliasValidation)
	ukDefinitionValidation = validation.String[string]("definition").Min(1).Max(200)
	ukQuantityValidation   = validation.String[string]("quantity").OneOf("mass", "length", "volume", "area")
	ukPartValidation       = validation.String[string]("part").OneOf("I", "II", "III", "IV", "V", "VI")
	ukSIValueValidation    = validation.Float[float64]("si-value").Min(0)
	ukSIRatioValidation    = validation.String[string]("si-ratio").Match(regexp.MustCompile(`^[1-9][0-9]*/[1-9][0-9]*$`))

	// ErrInvalidUKWeightsAndMeasuresAct1985 is wrapped by every
	// UKWeightsAndMeasuresAct1985 validation error.
	ErrInvalidUKWeightsAndMeasuresAct1985 = errorer.New("invalid uk weights and measures act 1985 unit")

	// Field sentinels shared by the model and its DTO.
	ErrId         = id.ErrInvalid
	ErrName       = errorer.New("name")
	ErrAliases    = errorer.New("aliases")
	ErrDefinition = errorer.New("definition")
	ErrQuantity   = errorer.New("quantity")
	ErrPart       = errorer.New("part")
	ErrSIValue    = errorer.New("si-value")
	ErrSIRatio    = errorer.New("si-ratio")

	// ErrSIEquivalent is wrapped when SI Value and SI Ratio are not exactly one
	// present.
	ErrSIEquivalent = errorer.New("si equivalent")

	errUKIdFn           = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrId)
	errUKNameFn         = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrName)
	errUKAliasesFn      = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrAliases)
	errUKDefinitionFn   = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrDefinition)
	errUKQuantityFn     = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrQuantity)
	errUKPartFn         = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrPart)
	errUKSIValueFn      = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrSIValue)
	errUKSIRatioFn      = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrSIRatio)
	errUKSIEquivalentFn = errorer.Func(ErrInvalidUKWeightsAndMeasuresAct1985, ErrSIEquivalent)
)

// UKWeightsAndMeasuresAct1985 is one unit of measurement defined in Schedule 1
// of the UK Weights and Measures Act 1985, with its name, its definition as
// written in the Act, the Part of the Schedule it's in, and its equivalent in
// SI units.
type UKWeightsAndMeasuresAct1985 struct {
	Id         id.ID                     `json:"id"`
	Name       string                    `json:"name"`
	Aliases    optioner.Option[[]string] `json:"aliases,omitzero"`
	Definition string                    `json:"definition"`
	Quantity   string                    `json:"quantity"`
	Part       string                    `json:"part"`
	SIValue    optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio    optioner.Option[string]   `json:"si-ratio,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidUKWeightsAndMeasuresAct1985 and the field's sentinel
// (ErrName, etc.). Name must be one of the file's names, and every other field
// must equal those of the entry with this Name in
// uk-weights-and-measures-act-1985.json. Exactly one of SI Value and SI Ratio
// must be present. Lengths are counted in characters (runes), not bytes.
func (this UKWeightsAndMeasuresAct1985) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errUKIdFn("%w", err))
	}

	if err := ukNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errUKNameFn("%w", err))
	} else if entry, ok := ukWeightsAndMeasuresAct1985ByName[this.Name]; !ok {
		errs = append(errs, errUKNameFn("%q is not a name in uk-weights-and-measures-act-1985.json", this.Name))
	} else {
		if !reflect.DeepEqual(this.Aliases, entry.Aliases) {
			errs = append(errs, errUKAliasesFn("must equal those of %q in uk-weights-and-measures-act-1985.json", this.Name))
		}

		if this.Definition != entry.Definition {
			errs = append(errs, errUKDefinitionFn("%q in uk-weights-and-measures-act-1985.json has %q", this.Name, entry.Definition))
		}

		if this.Quantity != entry.Quantity {
			errs = append(errs, errUKQuantityFn("%q in uk-weights-and-measures-act-1985.json has %q", this.Name, entry.Quantity))
		}

		if this.Part != entry.Part {
			errs = append(errs, errUKPartFn("%q in uk-weights-and-measures-act-1985.json is in part %q", this.Name, entry.Part))
		}

		if !reflect.DeepEqual(this.SIValue, entry.SIValue) {
			errs = append(errs, errUKSIValueFn("must equal that of %q in uk-weights-and-measures-act-1985.json", this.Name))
		}

		if !reflect.DeepEqual(this.SIRatio, entry.SIRatio) {
			errs = append(errs, errUKSIRatioFn("must equal that of %q in uk-weights-and-measures-act-1985.json", this.Name))
		}
	}

	if this.Aliases.Defined() {
		if err := ukAliasesValidation.Validate(this.Aliases.Get()); err != nil {
			errs = append(errs, errUKAliasesFn("%w", err))
		}
	}

	if err := ukDefinitionValidation.Validate(this.Definition); err != nil {
		errs = append(errs, errUKDefinitionFn("%w", err))
	}

	if err := ukQuantityValidation.Validate(this.Quantity); err != nil {
		errs = append(errs, errUKQuantityFn("%w", err))
	}

	if err := ukPartValidation.Validate(this.Part); err != nil {
		errs = append(errs, errUKPartFn("%w", err))
	}

	if this.SIValue.Defined() {
		if err := ukSIValueValidation.Validate(this.SIValue.Get()); err != nil {
			errs = append(errs, errUKSIValueFn("%w", err))
		}
	}

	if this.SIRatio.Defined() {
		if err := ukSIRatioValidation.Validate(this.SIRatio.Get()); err != nil {
			errs = append(errs, errUKSIRatioFn("%w", err))
		}
	}

	if this.SIValue.Defined() == this.SIRatio.Defined() {
		errs = append(errs, errUKSIEquivalentFn("exactly one of si-value and si-ratio is required"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this UKWeightsAndMeasuresAct1985) MarshalJSON() ([]byte, error) {
	type alias UKWeightsAndMeasuresAct1985
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// UKWeightsAndMeasuresAct1985. The receiver is unchanged on error or JSON null.
func (this *UKWeightsAndMeasuresAct1985) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias UKWeightsAndMeasuresAct1985
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := UKWeightsAndMeasuresAct1985(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewUKWeightsAndMeasuresAct1985 returns a validated
// UKWeightsAndMeasuresAct1985 with a new ID. Nil or empty aliases, and an empty
// SI Ratio, are treated as not present, and a nil SI Value is treated as not
// present.
func NewUKWeightsAndMeasuresAct1985(name string, aliases []string, definition, quantity, part string, siValue *float64, siRatio string) (UKWeightsAndMeasuresAct1985, error) {
	unit := UKWeightsAndMeasuresAct1985{
		Id:         id.Random(),
		Name:       name,
		Aliases:    optioner.OfSlice(aliases),
		Definition: definition,
		Quantity:   quantity,
		Part:       part,
		SIValue:    optioner.OfPtr(siValue),
		SIRatio:    optioner.OfZero(siRatio),
	}

	if err := unit.Validate(); err != nil {
		return UKWeightsAndMeasuresAct1985{}, err
	}

	return unit, nil
}

// MustNewUKWeightsAndMeasuresAct1985 is like NewUKWeightsAndMeasuresAct1985 but
// panics if the UKWeightsAndMeasuresAct1985 is invalid.
func MustNewUKWeightsAndMeasuresAct1985(name string, aliases []string, definition, quantity, part string, siValue *float64, siRatio string) UKWeightsAndMeasuresAct1985 {
	unit, err := NewUKWeightsAndMeasuresAct1985(name, aliases, definition, quantity, part, siValue, siRatio)

	if err != nil {
		panic(err)
	}

	return unit
}
