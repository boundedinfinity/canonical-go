// Package hl7_language implements the HL7Language data type.
//
// Source of truth: canonical-entities/docs/specifications/hl7/hl7-language.md
package hl7_language

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	hl7LanguageCodeValidation = validation.String[string]("code").Match(regexp.MustCompile(`^[a-z]{2,3}$`))
	hl7LanguageNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidHL7Language is wrapped by every HL7Language validation error.
	ErrInvalidHL7Language = errorer.New("invalid hl7 language")

	// Field sentinels shared by the model and its DTO.
	ErrId   = id.ErrInvalid
	ErrCode = errorer.New("code")
	ErrName = errorer.New("name")

	errHL7LanguageIdFn   = errorer.Func(ErrInvalidHL7Language, ErrId)
	errHL7LanguageCodeFn = errorer.Func(ErrInvalidHL7Language, ErrCode)
	errHL7LanguageNameFn = errorer.Func(ErrInvalidHL7Language, ErrName)
)

// HL7Language is one language code from the HL7 Terminology Languages value
// set, such as de or haw, with its English name. Code is compared in lower
// case, so an upper case code from another system still matches the set.
type HL7Language struct {
	Id   id.ID  `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidHL7Language and the field's sentinel (ErrCode,
// ErrName). Code must be one of the codes in hl7-language.json, and Name must
// equal the name it gives for that code.
func (this HL7Language) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHL7LanguageIdFn("%w", err))
	}

	code := strings.ToLower(this.Code)

	if err := hl7LanguageCodeValidation.Validate(code); err != nil {
		errs = append(errs, errHL7LanguageCodeFn("%w", err))
	} else if entry, ok := hl7LanguageByCode[code]; !ok {
		errs = append(errs, errHL7LanguageCodeFn("%q is not a code in hl7-language.json", this.Code))
	} else if entry != this.Name {
		errs = append(errs, errHL7LanguageNameFn("%q: must be %q, the name of %q in hl7-language.json", this.Name, entry, code))
	}

	if err := hl7LanguageNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errHL7LanguageNameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this HL7Language) MarshalJSON() ([]byte, error) {
	type alias HL7Language
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HL7Language. The code is lowercased before it is validated. The receiver is
// unchanged on error or JSON null.
func (this *HL7Language) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HL7Language
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	language := HL7Language(decoded)
	language.Code = strings.ToLower(language.Code)

	if err := language.Validate(); err != nil {
		return err
	}

	*this = language
	return nil
}

// NewHL7Language returns a validated HL7Language with a new ID. The code is
// lowercased before it is validated.
func NewHL7Language(code, name string) (HL7Language, error) {
	language := HL7Language{
		Id:   id.Random(),
		Code: strings.ToLower(code),
		Name: name,
	}

	if err := language.Validate(); err != nil {
		return HL7Language{}, err
	}

	return language, nil
}

// MustNewHL7Language is like NewHL7Language but panics if the HL7Language is
// invalid.
func MustNewHL7Language(code, name string) HL7Language {
	language, err := NewHL7Language(code, name)

	if err != nil {
		panic(err)
	}

	return language
}
