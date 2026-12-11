// Package country implements the Country and CountrySubdivision entities.
//
// Source of truth: canonical-entities/docs/location/country/country.md
package country

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	cc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	countryNameValidation    = validation.String[string]("name").Min(1).Max(100)
	countryAliasValidation   = validation.String[string]("").Min(1).Max(100)
	countryAliasesValidation = validation.Slice[string]("aliases").Min(1).Each(countryAliasValidation)

	// ErrInvalid is wrapped by every Country validation error.
	ErrInvalid = errorer.New("invalid country")
	ErrId      = id.ErrInvalid

	// The field sentinels are shared with CountrySubdivision.
	ErrName            = errorer.New("name")
	ErrAliases         = errorer.New("aliases")
	ErrISO3166         = errorer.New("iso-3166-1")
	ErrCommonwealth    = errorer.New("commonwealth-sport-country-code")
	ErrRequired        = errorer.New("required")
	ErrCountry         = errorer.New("country")
	ErrSubdivisionName = errorer.New("subdivision-name")
	ErrISO31662        = errorer.New("iso-3166-2")

	errIdFn           = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn         = errorer.Func(ErrInvalid, ErrName)
	errAliasesFn      = errorer.Func(ErrInvalid, ErrAliases)
	errISO3166Fn      = errorer.Func(ErrInvalid, ErrISO3166)
	errCommonwealthFn = errorer.Func(ErrInvalid, ErrCommonwealth)
	errRequiredFn     = errorer.Func(ErrInvalid, ErrRequired)
)

// Country is a country or territory, independent of any one coding standard.
// It links to the entry for it in each standard that has one. The linked
// records are not owned.
type Country struct {
	Id           id.ID                             `json:"id"`
	Name         optioner.Option[string]           `json:"name,omitzero"`
	Aliases      optioner.Option[[]string]         `json:"aliases,omitzero"`
	ISO3166      optioner.Option[iso_3166.ISO3166] `json:"iso-3166-1,omitzero"`
	Commonwealth optioner.Option[cc.CountryCode]   `json:"commonwealth-sport-country-code,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. At least one field must be
// present. Lengths are counted in characters (runes), not bytes.
func (this Country) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Name.Empty() && this.Aliases.Empty() && this.ISO3166.Empty() && this.Commonwealth.Empty() {
		errs = append(errs, errRequiredFn(""))
	}

	if this.Name.Defined() {
		if err := countryNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errNameFn("%w", err))
		}
	}

	if this.Aliases.Defined() {
		aliases := this.Aliases.Get()

		if err := countryAliasesValidation.Validate(aliases); err != nil {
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

	if this.ISO3166.Defined() {
		if err := this.ISO3166.Get().Validate(); err != nil {
			errs = append(errs, errISO3166Fn("%w", err))
		}
	}

	if this.Commonwealth.Defined() {
		if err := this.Commonwealth.Get().Validate(); err != nil {
			errs = append(errs, errCommonwealthFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Country) MarshalJSON() ([]byte, error) {
	type alias Country
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Country.
// The receiver is unchanged on error or JSON null.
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

// New returns a validated Country with a new ID. Pass optioner.None for any
// part that is not present.
func New(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	iso optioner.Option[iso_3166.ISO3166],
	commonwealth optioner.Option[cc.CountryCode],
) (Country, error) {
	country := Country{
		Id:           id.Random(),
		Name:         name,
		Aliases:      aliases,
		ISO3166:      iso,
		Commonwealth: commonwealth,
	}

	if err := country.Validate(); err != nil {
		return Country{}, err
	}

	return country, nil
}

// MustNew is like New but panics if the Country is invalid.
func MustNew(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	iso optioner.Option[iso_3166.ISO3166],
	commonwealth optioner.Option[cc.CountryCode],
) Country {
	country, err := New(name, aliases, iso, commonwealth)

	if err != nil {
		panic(err)
	}

	return country
}
