// Package iso_639 implements the ISO639 data type.
//
// Source of truth: canonical-entities/docs/specifications/iso/iso-639.md
package iso_639

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	set3CodeValidation              = validation.String[string]("set-3-code").Match(regexp.MustCompile(`^[a-z]{3}$`))
	set2BibliographicCodeValidation = validation.String[string]("set-2-bibliographic-code").Match(regexp.MustCompile(`^[a-z]{3}$`))
	set2TerminologyCodeValidation   = validation.String[string]("set-2-terminology-code").Match(regexp.MustCompile(`^[a-z]{3}$`))
	set1CodeValidation              = validation.String[string]("set-1-code").Match(regexp.MustCompile(`^[a-z]{2}$`))
	scopeValidation                 = validation.String[string]("scope").OneOf("Individual", "Macrolanguage", "Special")
	typeValidation                  = validation.String[string]("type").OneOf("Living", "Historical", "Extinct", "Constructed", "Special")
	nameValidation                  = validation.String[string]("name").Min(1).Max(150)

	// ErrInvalidISO639 is wrapped by every ISO639 validation error.
	ErrInvalidISO639 = errorer.New("invalid iso 639")

	// Field sentinels shared by the model and its DTO.
	ErrId                    = id.ErrInvalid
	ErrSet3Code              = errorer.New("set-3-code")
	ErrSet2BibliographicCode = errorer.New("set-2-bibliographic-code")
	ErrSet2TerminologyCode   = errorer.New("set-2-terminology-code")
	ErrSet1Code              = errorer.New("set-1-code")
	ErrScope                 = errorer.New("scope")
	ErrType                  = errorer.New("type")
	ErrName                  = errorer.New("name")

	errISO639IdFn                    = errorer.Func(ErrInvalidISO639, ErrId)
	errISO639Set3CodeFn              = errorer.Func(ErrInvalidISO639, ErrSet3Code)
	errISO639Set2BibliographicCodeFn = errorer.Func(ErrInvalidISO639, ErrSet2BibliographicCode)
	errISO639Set2TerminologyCodeFn   = errorer.Func(ErrInvalidISO639, ErrSet2TerminologyCode)
	errISO639Set1CodeFn              = errorer.Func(ErrInvalidISO639, ErrSet1Code)
	errISO639ScopeFn                 = errorer.Func(ErrInvalidISO639, ErrScope)
	errISO639TypeFn                  = errorer.Func(ErrInvalidISO639, ErrType)
	errISO639NameFn                  = errorer.Func(ErrInvalidISO639, ErrName)
)

// ISO639 is one language in ISO 639, with its codes from Set 1, Set 2, and Set
// 3 and its English reference name. Codes are compared in lower case, so an
// upper case code from another system still matches the data.
type ISO639 struct {
	Id                    id.ID                   `json:"id"`
	Set3Code              string                  `json:"set-3-code"`
	Set2BibliographicCode optioner.Option[string] `json:"set-2-bibliographic-code,omitzero"`
	Set2TerminologyCode   optioner.Option[string] `json:"set-2-terminology-code,omitzero"`
	Set1Code              optioner.Option[string] `json:"set-1-code,omitzero"`
	Scope                 string                  `json:"scope"`
	Type                  string                  `json:"type"`
	Name                  string                  `json:"name"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidISO639 and the field's sentinel (ErrSet3Code,
// ErrName, ...). Optional codes are checked only when they are present, and
// Set3Code must be one of the set-3 values in iso-639.json.
func (this ISO639) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errISO639IdFn("%w", err))
	}

	set3Code := strings.ToLower(this.Set3Code)

	if err := set3CodeValidation.Validate(set3Code); err != nil {
		errs = append(errs, errISO639Set3CodeFn("%w", err))
	} else if _, ok := iso639Set3Codes[set3Code]; !ok {
		errs = append(errs, errISO639Set3CodeFn("%q is not a set-3 code in iso-639.json", this.Set3Code))
	}

	if this.Set2BibliographicCode.Defined() {
		code := strings.ToLower(this.Set2BibliographicCode.Get())

		if err := set2BibliographicCodeValidation.Validate(code); err != nil {
			errs = append(errs, errISO639Set2BibliographicCodeFn("%w", err))
		}
	}

	if this.Set2TerminologyCode.Defined() {
		code := strings.ToLower(this.Set2TerminologyCode.Get())

		if err := set2TerminologyCodeValidation.Validate(code); err != nil {
			errs = append(errs, errISO639Set2TerminologyCodeFn("%w", err))
		}
	}

	if this.Set1Code.Defined() {
		code := strings.ToLower(this.Set1Code.Get())

		if err := set1CodeValidation.Validate(code); err != nil {
			errs = append(errs, errISO639Set1CodeFn("%w", err))
		}
	}

	if err := scopeValidation.Validate(this.Scope); err != nil {
		errs = append(errs, errISO639ScopeFn("%w", err))
	}

	if err := typeValidation.Validate(this.Type); err != nil {
		errs = append(errs, errISO639TypeFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errISO639NameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISO639) MarshalJSON() ([]byte, error) {
	type alias ISO639
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded ISO639.
// The codes are lowercased before they are validated. The receiver is
// unchanged on error or JSON null.
func (this *ISO639) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO639
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	language := lowerISO639(ISO639(decoded))

	if err := language.Validate(); err != nil {
		return err
	}

	*this = language
	return nil
}

// NewISO639 returns a validated ISO639 with a new ID. The codes are lowercased
// before they are validated. An empty optional code is treated as not present.
func NewISO639(set3, set2b, set2t, set1, scope, typ, name string) (ISO639, error) {
	language := lowerISO639(ISO639{
		Id:                    id.Random(),
		Set3Code:              set3,
		Set2BibliographicCode: optioner.OfZero(set2b),
		Set2TerminologyCode:   optioner.OfZero(set2t),
		Set1Code:              optioner.OfZero(set1),
		Scope:                 scope,
		Type:                  typ,
		Name:                  name,
	})

	if err := language.Validate(); err != nil {
		return ISO639{}, err
	}

	return language, nil
}

// lowerISO639 returns language with every code lowercased.
func lowerISO639(language ISO639) ISO639 {
	language.Set3Code = strings.ToLower(language.Set3Code)

	if language.Set2BibliographicCode.Defined() {
		language.Set2BibliographicCode = optioner.Some(strings.ToLower(language.Set2BibliographicCode.Get()))
	}

	if language.Set2TerminologyCode.Defined() {
		language.Set2TerminologyCode = optioner.Some(strings.ToLower(language.Set2TerminologyCode.Get()))
	}

	if language.Set1Code.Defined() {
		language.Set1Code = optioner.Some(strings.ToLower(language.Set1Code.Get()))
	}

	return language
}

// MustNewISO639 is like NewISO639 but panics if the ISO639 is invalid.
func MustNewISO639(set3, set2b, set2t, set1, scope, typ, name string) ISO639 {
	language, err := NewISO639(set3, set2b, set2t, set1, scope, typ, name)

	if err != nil {
		panic(err)
	}

	return language
}
