// Package country implements the Country entity and lookups over a set of
// countries.
//
// Source of truth: domain-model/location/country/country.md
package country

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation    = validation.String[string]("name").Min(1).Max(100)
	aliasValidation   = validation.String[string]("").Min(1).Max(100)
	aliasesValidation = validation.Slice[string]("aliases").Min(1).Each(aliasValidation)

	// ErrInvalid is wrapped by every Country validation error.
	ErrInvalid = errorer.New("invalid country")
	ErrId      = id.ErrInvalid
	ErrName    = errorer.New("name")
	ErrAliases = errorer.New("aliases")
	ErrIso3166 = errorer.New("iso-3166")

	errIdFn      = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn    = errorer.Func(ErrInvalid, ErrName)
	errAliasesFn = errorer.Func(ErrInvalid, ErrAliases)
	errIso3166Fn = errorer.Func(ErrInvalid, ErrIso3166)
)

// Country is a country, dependent territory, or special area of geographical
// interest, with a readable name, the other names people use for it, and its
// ISO 3166-1 codes.
type Country struct {
	Id      id.ID                     `json:"id"`
	Name    string                    `json:"name"`
	Aliases optioner.Option[[]string] `json:"aliases,omitzero"`
	Iso3166 iso3166.CountryCode       `json:"iso-3166"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalid and the field's sentinel (ErrName, etc.).
// Lengths are counted in characters (runes), not bytes.
func (this Country) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Aliases.Defined() {
		if err := aliasesValidation.Validate(this.Aliases.Get()); err != nil {
			errs = append(errs, errAliasesFn("%w", err))
		}
	}

	if err := this.Iso3166.Validate(); err != nil {
		errs = append(errs, errIso3166Fn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Country) MarshalJSON() ([]byte, error) {
	type alias Country
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Country. A JSON null leaves the Country unchanged.
func (this *Country) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Country
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	country := Country(decoded)

	if err := country.Validate(); err != nil {
		return err
	}

	*this = country
	return nil
}

// New returns a validated Country with a new ID.
// A nil or empty aliases slice is treated as not present.
func New(name string, aliases []string, iso iso3166.CountryCode) (Country, error) {
	country := Country{
		Id:      id.New(),
		Name:    name,
		Aliases: optioner.OfSlice(aliases),
		Iso3166: iso,
	}

	if err := country.Validate(); err != nil {
		return Country{}, err
	}

	return country, nil
}

// MustNew is like New but panics if the Country is invalid.
func MustNew(name string, aliases []string, iso iso3166.CountryCode) Country {
	country, err := New(name, aliases, iso)

	if err != nil {
		panic(err)
	}

	return country
}
