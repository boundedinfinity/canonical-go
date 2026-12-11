// Package nist_handbook_44 implements the NISTHandbook44 data type.
//
// Source of truth: canonical-entities/docs/specifications/nist/nist-handbook-44.md
package nist_handbook_44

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
	nistHandbook44NameValidation          = validation.String[string]("name").Min(1).Max(50)
	nistHandbook44AliasValidation         = validation.String[string]("alias").Min(1).Max(50)
	nistHandbook44AliasesValidation       = validation.Slice[string]("aliases").Min(1).Each(nistHandbook44AliasValidation)
	nistHandbook44AbbreviationValidation  = validation.String[string]("abbreviation").Min(1).Max(10)
	nistHandbook44AbbreviationsValidation = validation.Slice[string]("abbreviations").Min(1).Each(nistHandbook44AbbreviationValidation)
	nistHandbook44QuantityValidation      = validation.String[string]("quantity").OneOf("mass", "length", "volume", "area")
	nistHandbook44SystemValidation        = validation.String[string]("system").OneOf("metric", "avoirdupois", "troy", "apothecaries", "us-customary", "surveyors-chain", "us-survey", "us-liquid", "us-dry")
	nistHandbook44SIValueValidation       = validation.Float[float64]("si-value").Min(0)
	nistHandbook44SIRatioValidation       = validation.String[string]("si-ratio").Match(regexp.MustCompile(`^[1-9][0-9]*/[1-9][0-9]*$`))

	// ErrInvalidNISTHandbook44 is wrapped by every NISTHandbook44 validation
	// error.
	ErrInvalidNISTHandbook44 = errorer.New("invalid nist handbook 44 unit")

	// Field sentinels shared by the model and its DTO.
	ErrId            = id.ErrInvalid
	ErrName          = errorer.New("name")
	ErrAliases       = errorer.New("aliases")
	ErrAbbreviations = errorer.New("abbreviations")
	ErrQuantity      = errorer.New("quantity")
	ErrSystem        = errorer.New("system")
	ErrSIValue       = errorer.New("si-value")
	ErrSIRatio       = errorer.New("si-ratio")

	// ErrSIEquivalent is wrapped when SI Value and SI Ratio are not exactly
	// one present.
	ErrSIEquivalent = errorer.New("si equivalent")

	errNISTHandbook44IdFn            = errorer.Func(ErrInvalidNISTHandbook44, ErrId)
	errNISTHandbook44NameFn          = errorer.Func(ErrInvalidNISTHandbook44, ErrName)
	errNISTHandbook44AliasesFn       = errorer.Func(ErrInvalidNISTHandbook44, ErrAliases)
	errNISTHandbook44AbbreviationsFn = errorer.Func(ErrInvalidNISTHandbook44, ErrAbbreviations)
	errNISTHandbook44QuantityFn      = errorer.Func(ErrInvalidNISTHandbook44, ErrQuantity)
	errNISTHandbook44SystemFn        = errorer.Func(ErrInvalidNISTHandbook44, ErrSystem)
	errNISTHandbook44SIValueFn       = errorer.Func(ErrInvalidNISTHandbook44, ErrSIValue)
	errNISTHandbook44SIRatioFn       = errorer.Func(ErrInvalidNISTHandbook44, ErrSIRatio)
	errNISTHandbook44SIEquivalentFn  = errorer.Func(ErrInvalidNISTHandbook44, ErrSIEquivalent)
)

// NISTHandbook44 is one unit of measurement listed in NIST Handbook 44,
// Appendix C, General Tables of Units of Measurement, with its name,
// abbreviations, measurement system, and equivalent in SI units.
type NISTHandbook44 struct {
	Id            id.ID                     `json:"id"`
	Name          string                    `json:"name"`
	Aliases       optioner.Option[[]string] `json:"aliases,omitzero"`
	Abbreviations optioner.Option[[]string] `json:"abbreviations,omitzero"`
	Quantity      string                    `json:"quantity"`
	System        string                    `json:"system"`
	SIValue       optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio       optioner.Option[string]   `json:"si-ratio,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidNISTHandbook44 and the field's sentinel (ErrName,
// etc.). Name must be one of the file's names, and every other field must
// equal those of the entry with this Name in nist-handbook-44.json. Exactly
// one of SI Value and SI Ratio must be present. Lengths are counted in
// characters (runes), not bytes.
func (this NISTHandbook44) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNISTHandbook44IdFn("%w", err))
	}

	if err := nistHandbook44NameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNISTHandbook44NameFn("%w", err))
	} else if entry, ok := nistHandbook44ByName[this.Name]; !ok {
		errs = append(errs, errNISTHandbook44NameFn("%q is not a name in nist-handbook-44.json", this.Name))
	} else {
		if !reflect.DeepEqual(this.Aliases, entry.Aliases) {
			errs = append(errs, errNISTHandbook44AliasesFn("must equal those of %q in nist-handbook-44.json", this.Name))
		}

		if !reflect.DeepEqual(this.Abbreviations, entry.Abbreviations) {
			errs = append(errs, errNISTHandbook44AbbreviationsFn("must equal those of %q in nist-handbook-44.json", this.Name))
		}

		if this.Quantity != entry.Quantity {
			errs = append(errs, errNISTHandbook44QuantityFn("%q in nist-handbook-44.json has %q", this.Name, entry.Quantity))
		}

		if this.System != entry.System {
			errs = append(errs, errNISTHandbook44SystemFn("%q in nist-handbook-44.json has %q", this.Name, entry.System))
		}

		if !reflect.DeepEqual(this.SIValue, entry.SIValue) {
			errs = append(errs, errNISTHandbook44SIValueFn("must equal that of %q in nist-handbook-44.json", this.Name))
		}

		if !reflect.DeepEqual(this.SIRatio, entry.SIRatio) {
			errs = append(errs, errNISTHandbook44SIRatioFn("must equal that of %q in nist-handbook-44.json", this.Name))
		}
	}

	if this.Aliases.Defined() {
		if err := nistHandbook44AliasesValidation.Validate(this.Aliases.Get()); err != nil {
			errs = append(errs, errNISTHandbook44AliasesFn("%w", err))
		}
	}

	if this.Abbreviations.Defined() {
		if err := nistHandbook44AbbreviationsValidation.Validate(this.Abbreviations.Get()); err != nil {
			errs = append(errs, errNISTHandbook44AbbreviationsFn("%w", err))
		}
	}

	if err := nistHandbook44QuantityValidation.Validate(this.Quantity); err != nil {
		errs = append(errs, errNISTHandbook44QuantityFn("%w", err))
	}

	if err := nistHandbook44SystemValidation.Validate(this.System); err != nil {
		errs = append(errs, errNISTHandbook44SystemFn("%w", err))
	}

	if this.SIValue.Defined() {
		if err := nistHandbook44SIValueValidation.Validate(this.SIValue.Get()); err != nil {
			errs = append(errs, errNISTHandbook44SIValueFn("%w", err))
		}
	}

	if this.SIRatio.Defined() {
		if err := nistHandbook44SIRatioValidation.Validate(this.SIRatio.Get()); err != nil {
			errs = append(errs, errNISTHandbook44SIRatioFn("%w", err))
		}
	}

	if this.SIValue.Defined() == this.SIRatio.Defined() {
		errs = append(errs, errNISTHandbook44SIEquivalentFn("exactly one of si-value and si-ratio is required"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NISTHandbook44) MarshalJSON() ([]byte, error) {
	type alias NISTHandbook44
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NISTHandbook44. The receiver is unchanged on error or JSON null.
func (this *NISTHandbook44) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NISTHandbook44
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	unit := NISTHandbook44(decoded)

	if err := unit.Validate(); err != nil {
		return err
	}

	*this = unit
	return nil
}

// NewNISTHandbook44 returns a validated NISTHandbook44 with a new ID. Nil or
// empty aliases and abbreviations, and an empty SI Ratio, are treated as not
// present, and a nil SI Value is treated as not present.
func NewNISTHandbook44(name string, aliases, abbreviations []string, quantity, system string, siValue *float64, siRatio string) (NISTHandbook44, error) {
	unit := NISTHandbook44{
		Id:            id.Random(),
		Name:          name,
		Aliases:       optioner.OfSlice(aliases),
		Abbreviations: optioner.OfSlice(abbreviations),
		Quantity:      quantity,
		System:        system,
		SIValue:       optioner.OfPtr(siValue),
		SIRatio:       optioner.OfZero(siRatio),
	}

	if err := unit.Validate(); err != nil {
		return NISTHandbook44{}, err
	}

	return unit, nil
}

// MustNewNISTHandbook44 is like NewNISTHandbook44 but panics if the
// NISTHandbook44 is invalid.
func MustNewNISTHandbook44(name string, aliases, abbreviations []string, quantity, system string, siValue *float64, siRatio string) NISTHandbook44 {
	unit, err := NewNISTHandbook44(name, aliases, abbreviations, quantity, system, siValue, siRatio)

	if err != nil {
		panic(err)
	}

	return unit
}
