// Package ucum implements the UCUM data type.
//
// Source of truth: canonical-entities/docs/specifications/ucum/ucum.md
package ucum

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
	ucumCodeValidation            = validation.String[string]("code").Min(1).Max(20)
	ucumCaseInsensitiveValidation = validation.String[string]("case-insensitive-code").Min(1).Max(20)
	ucumNameValidation            = validation.String[string]("name").Min(1).Max(50)
	ucumAliasValidation           = validation.String[string]("alias").Min(1).Max(50)
	ucumAliasesValidation         = validation.Slice[string]("aliases").Min(1).Each(ucumAliasValidation)
	ucumPrintSymbolValidation     = validation.String[string]("print-symbol").Min(1).Max(10)
	ucumQuantityValidation        = validation.String[string]("quantity").OneOf("mass", "length", "volume", "area", "angle", "voltage", "electric-current")
	ucumClassValidation           = validation.String[string]("class").OneOf("si", "iso1000", "const", "intcust", "us-lengths", "brit-length", "us-volumes", "brit-volumes", "avoirdupois", "troy", "apoth", "typeset", "clinical", "misc")
	ucumSIValueValidation         = validation.Float[float64]("si-value").Min(0)
	ucumSIRatioValidation         = validation.String[string]("si-ratio").Match(regexp.MustCompile(`^[1-9][0-9]*/[1-9][0-9]*$`))

	// ErrInvalidUCUM is wrapped by every UCUM validation error.
	ErrInvalidUCUM = errorer.New("invalid ucum unit")

	// Field sentinels shared by the model and its DTO.
	ErrId                  = id.ErrInvalid
	ErrCode                = errorer.New("code")
	ErrCaseInsensitiveCode = errorer.New("case-insensitive-code")
	ErrName                = errorer.New("name")
	ErrAliases             = errorer.New("aliases")
	ErrPrintSymbol         = errorer.New("print-symbol")
	ErrQuantity            = errorer.New("quantity")
	ErrClass               = errorer.New("class")
	ErrMetric              = errorer.New("metric")
	ErrSIValue             = errorer.New("si-value")
	ErrSIRatio             = errorer.New("si-ratio")
	ErrPiMultiple          = errorer.New("pi-multiple")

	// ErrSIEquivalent is wrapped when SI Value and SI Ratio are not exactly one
	// present.
	ErrSIEquivalent = errorer.New("si equivalent")

	errUCUMIdFn                  = errorer.Func(ErrInvalidUCUM, ErrId)
	errUCUMCodeFn                = errorer.Func(ErrInvalidUCUM, ErrCode)
	errUCUMCaseInsensitiveCodeFn = errorer.Func(ErrInvalidUCUM, ErrCaseInsensitiveCode)
	errUCUMNameFn                = errorer.Func(ErrInvalidUCUM, ErrName)
	errUCUMAliasesFn             = errorer.Func(ErrInvalidUCUM, ErrAliases)
	errUCUMPrintSymbolFn         = errorer.Func(ErrInvalidUCUM, ErrPrintSymbol)
	errUCUMQuantityFn            = errorer.Func(ErrInvalidUCUM, ErrQuantity)
	errUCUMClassFn               = errorer.Func(ErrInvalidUCUM, ErrClass)
	errUCUMMetricFn              = errorer.Func(ErrInvalidUCUM, ErrMetric)
	errUCUMSIValueFn             = errorer.Func(ErrInvalidUCUM, ErrSIValue)
	errUCUMSIRatioFn             = errorer.Func(ErrInvalidUCUM, ErrSIRatio)
	errUCUMPiMultipleFn          = errorer.Func(ErrInvalidUCUM, ErrPiMultiple)
	errUCUMSIEquivalentFn        = errorer.Func(ErrInvalidUCUM, ErrSIEquivalent)
)

// UCUM is one unit of measure from the Unified Code for Units of Measure
// (UCUM), with its case-sensitive code, names, print symbol, class, and
// equivalent in SI units, and whether that equivalent is a multiple of π.
type UCUM struct {
	Id                  id.ID                     `json:"id"`
	Code                string                    `json:"code"`
	CaseInsensitiveCode string                    `json:"case-insensitive-code"`
	Name                string                    `json:"name"`
	Aliases             optioner.Option[[]string] `json:"aliases,omitzero"`
	PrintSymbol         optioner.Option[string]   `json:"print-symbol,omitzero"`
	Quantity            string                    `json:"quantity"`
	Class               string                    `json:"class"`
	Metric              bool                      `json:"metric"`
	SIValue             optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio             optioner.Option[string]   `json:"si-ratio,omitzero"`
	PiMultiple          optioner.Option[bool]     `json:"pi-multiple,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidUCUM and the field's sentinel (ErrCode, etc.). Code
// must be one of the file's codes, and every other field must equal those of
// the entry with this Code in ucum.json. Exactly one of SI Value and SI Ratio
// must be present. Lengths are counted in characters (runes), not bytes.
func (this UCUM) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errUCUMIdFn("%w", err))
	}

	if err := ucumCodeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errUCUMCodeFn("%w", err))
	} else if entry, ok := ucumByCode[this.Code]; !ok {
		errs = append(errs, errUCUMCodeFn("%q is not a code in ucum.json", this.Code))
	} else {
		if this.CaseInsensitiveCode != entry.CaseInsensitiveCode {
			errs = append(errs, errUCUMCaseInsensitiveCodeFn("%q in ucum.json has %q", this.Code, entry.CaseInsensitiveCode))
		}

		if this.Name != entry.Name {
			errs = append(errs, errUCUMNameFn("%q in ucum.json has %q", this.Code, entry.Name))
		}

		if !reflect.DeepEqual(this.Aliases, entry.Aliases) {
			errs = append(errs, errUCUMAliasesFn("must equal those of %q in ucum.json", this.Code))
		}

		if !reflect.DeepEqual(this.PrintSymbol, entry.PrintSymbol) {
			errs = append(errs, errUCUMPrintSymbolFn("must equal that of %q in ucum.json", this.Code))
		}

		if this.Quantity != entry.Quantity {
			errs = append(errs, errUCUMQuantityFn("%q in ucum.json has %q", this.Code, entry.Quantity))
		}

		if this.Class != entry.Class {
			errs = append(errs, errUCUMClassFn("%q in ucum.json has %q", this.Code, entry.Class))
		}

		if this.Metric != entry.Metric {
			errs = append(errs, errUCUMMetricFn("%q in ucum.json has %t", this.Code, entry.Metric))
		}

		if !reflect.DeepEqual(this.SIValue, entry.SIValue) {
			errs = append(errs, errUCUMSIValueFn("must equal that of %q in ucum.json", this.Code))
		}

		if !reflect.DeepEqual(this.SIRatio, entry.SIRatio) {
			errs = append(errs, errUCUMSIRatioFn("must equal that of %q in ucum.json", this.Code))
		}

		if !reflect.DeepEqual(this.PiMultiple, entry.PiMultiple) {
			errs = append(errs, errUCUMPiMultipleFn("must equal that of %q in ucum.json", this.Code))
		}
	}

	if err := ucumCaseInsensitiveValidation.Validate(this.CaseInsensitiveCode); err != nil {
		errs = append(errs, errUCUMCaseInsensitiveCodeFn("%w", err))
	}

	if err := ucumNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errUCUMNameFn("%w", err))
	}

	if this.Aliases.Defined() {
		if err := ucumAliasesValidation.Validate(this.Aliases.Get()); err != nil {
			errs = append(errs, errUCUMAliasesFn("%w", err))
		}
	}

	if this.PrintSymbol.Defined() {
		if err := ucumPrintSymbolValidation.Validate(this.PrintSymbol.Get()); err != nil {
			errs = append(errs, errUCUMPrintSymbolFn("%w", err))
		}
	}

	if err := ucumQuantityValidation.Validate(this.Quantity); err != nil {
		errs = append(errs, errUCUMQuantityFn("%w", err))
	}

	if err := ucumClassValidation.Validate(this.Class); err != nil {
		errs = append(errs, errUCUMClassFn("%w", err))
	}

	if this.SIValue.Defined() {
		if err := ucumSIValueValidation.Validate(this.SIValue.Get()); err != nil {
			errs = append(errs, errUCUMSIValueFn("%w", err))
		}
	}

	if this.SIRatio.Defined() {
		if err := ucumSIRatioValidation.Validate(this.SIRatio.Get()); err != nil {
			errs = append(errs, errUCUMSIRatioFn("%w", err))
		}
	}

	if this.SIValue.Defined() == this.SIRatio.Defined() {
		errs = append(errs, errUCUMSIEquivalentFn("exactly one of si-value and si-ratio is required"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this UCUM) MarshalJSON() ([]byte, error) {
	type alias UCUM
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded UCUM.
// The receiver is unchanged on error or JSON null.
func (this *UCUM) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias UCUM
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := UCUM(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewUCUM returns a validated UCUM with a new ID. Nil or empty aliases, and an
// empty print symbol or SI Ratio, are treated as not present, and a nil SI
// Value or Pi Multiple is treated as not present.
func NewUCUM(code, caseInsensitiveCode, name string, aliases []string, printSymbol, quantity, class string, metric bool, siValue *float64, siRatio string, piMultiple *bool) (UCUM, error) {
	unit := UCUM{
		Id:                  id.Random(),
		Code:                code,
		CaseInsensitiveCode: caseInsensitiveCode,
		Name:                name,
		Aliases:             optioner.OfSlice(aliases),
		PrintSymbol:         optioner.OfZero(printSymbol),
		Quantity:            quantity,
		Class:               class,
		Metric:              metric,
		SIValue:             optioner.OfPtr(siValue),
		SIRatio:             optioner.OfZero(siRatio),
		PiMultiple:          optioner.OfPtr(piMultiple),
	}

	if err := unit.Validate(); err != nil {
		return UCUM{}, err
	}

	return unit, nil
}

// MustNewUCUM is like NewUCUM but panics if the UCUM is invalid.
func MustNewUCUM(code, caseInsensitiveCode, name string, aliases []string, printSymbol, quantity, class string, metric bool, siValue *float64, siRatio string, piMultiple *bool) UCUM {
	unit, err := NewUCUM(code, caseInsensitiveCode, name, aliases, printSymbol, quantity, class, metric, siValue, siRatio, piMultiple)

	if err != nil {
		panic(err)
	}

	return unit
}
