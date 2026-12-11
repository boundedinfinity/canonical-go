// Package language implements the Language entity.
//
// Source of truth: canonical-entities/docs/language/language.md
package language

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation    = validation.String[string]("name").Min(1).Max(100)
	aliasValidation   = validation.String[string]("").Min(1).Max(100)
	aliasesValidation = validation.Slice[string]("aliases").Min(1).Each(aliasValidation)

	// ErrInvalid is wrapped by every Language validation error.
	ErrInvalid     = errorer.New("invalid language")
	ErrId          = id.ErrInvalid
	ErrName        = errorer.New("name")
	ErrAliases     = errorer.New("aliases")
	ErrISO639      = errorer.New("iso-639")
	ErrHL7Language = errorer.New("hl7-language")

	// ErrRequired is returned when every field is absent.
	ErrRequired = errorer.New("at least one field is required")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errAliasesFn     = errorer.Func(ErrInvalid, ErrAliases)
	errISO639Fn      = errorer.Func(ErrInvalid, ErrISO639)
	errHL7LanguageFn = errorer.Func(ErrInvalid, ErrHL7Language)
	errRequiredFn    = errorer.Func(ErrInvalid, ErrRequired)
)

// Language is a human language such as English or German, independent of any
// one coding standard. It links to the entry for it in each standard that has
// one. The linked records are not owned.
type Language struct {
	Id          id.ID                                     `json:"id"`
	Name        optioner.Option[string]                   `json:"name,omitzero"`
	Aliases     optioner.Option[[]string]                 `json:"aliases,omitzero"`
	ISO639      optioner.Option[iso_639.ISO639]           `json:"iso-639,omitzero"`
	HL7Language optioner.Option[hl7_language.HL7Language] `json:"hl7-language,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. At least one field must
// be present. Lengths are counted in characters (runes), not bytes.
func (this Language) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Name.Empty() && this.Aliases.Empty() && this.ISO639.Empty() && this.HL7Language.Empty() {
		errs = append(errs, errRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := nameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
		}
	}

	if this.Aliases.Defined() {
		aliases := this.Aliases.Get()

		if err := aliasesValidation.Validate(aliases); err != nil {
			errs = append(errs, errAliasesFn("%w", err))
		}

		seen := map[string]int{}

		for i, alias := range aliases {
			if j, ok := seen[alias]; ok {
				errs = append(errs, errAliasesFn("[%d] %q repeats [%d]", i, alias, j))
			} else {
				seen[alias] = i
			}
		}
	}

	if this.ISO639.Defined() {
		if err := this.ISO639.Get().Validate(); err != nil {
			errs = append(errs, errISO639Fn("%w", err))
		}
	}

	if this.HL7Language.Defined() {
		if err := this.HL7Language.Get().Validate(); err != nil {
			errs = append(errs, errHL7LanguageFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Language) MarshalJSON() ([]byte, error) {
	type alias Language
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Language. The receiver is unchanged on error or JSON null.
func (this *Language) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Language
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	language := Language(decoded)

	if err := language.Validate(); err != nil {
		return err
	}

	*this = language
	return nil
}

// New returns a validated Language with a new ID. Pass optioner.None for any
// part that is not present.
func New(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	iso_639 optioner.Option[iso_639.ISO639],
	hl7Language optioner.Option[hl7_language.HL7Language],
) (Language, error) {
	language := Language{
		Id:          id.Random(),
		Name:        name,
		Aliases:     aliases,
		ISO639:      iso_639,
		HL7Language: hl7Language,
	}

	if err := language.Validate(); err != nil {
		return Language{}, err
	}

	return language, nil
}

// MustNew is like New but panics if the Language is invalid.
func MustNew(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	iso_639 optioner.Option[iso_639.ISO639],
	hl7Language optioner.Option[hl7_language.HL7Language],
) Language {
	language, err := New(name, aliases, iso_639, hl7Language)

	if err != nil {
		panic(err)
	}

	return language
}
