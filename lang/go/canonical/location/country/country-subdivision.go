package country

// Source of truth: canonical-entities/docs/location/country/country-subdivision.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	subdivisionNameValidation    = validation.String[string]("name").Min(1).Max(100)
	subdivisionAliasValidation   = validation.String[string]("").Min(1).Max(100)
	subdivisionAliasesValidation = validation.Slice[string]("aliases").Min(1).Each(subdivisionAliasValidation)
	subdivisionKindValidation    = validation.String[string]("subdivision-name").Min(1).Max(50)

	// ErrInvalidCountrySubdivision is wrapped by every CountrySubdivision
	// validation error.
	ErrInvalidCountrySubdivision = errorer.New("invalid country subdivision")

	errSubdivisionIdFn       = errorer.Func(ErrInvalidCountrySubdivision, id.ErrInvalid)
	errSubdivisionNameFn     = errorer.Func(ErrInvalidCountrySubdivision, ErrName)
	errSubdivisionAliasesFn  = errorer.Func(ErrInvalidCountrySubdivision, ErrAliases)
	errSubdivisionKindFn     = errorer.Func(ErrInvalidCountrySubdivision, ErrSubdivisionName)
	errSubdivisionCountryFn  = errorer.Func(ErrInvalidCountrySubdivision, ErrCountry)
	errSubdivisionISO31662Fn = errorer.Func(ErrInvalidCountrySubdivision, ErrISO31662)
	errSubdivisionRequiredFn = errorer.Func(ErrInvalidCountrySubdivision, ErrRequired)
)

// CountrySubdivision is a principal subdivision of a Country, such as a state,
// province or region, independent of any one coding standard. It owns nothing:
// the Country and the ISO 3166-2 entry exist on their own.
type CountrySubdivision struct {
	Id              id.ID                                `json:"id"`
	Name            optioner.Option[string]              `json:"name,omitzero"`
	Aliases         optioner.Option[[]string]            `json:"aliases,omitzero"`
	SubdivisionName optioner.Option[string]              `json:"subdivision-name,omitzero"`
	Country         Country                              `json:"country"`
	ISO31662        optioner.Option[iso_3166_2.ISO31662] `json:"iso-3166-2,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidCountrySubdivision and the field's sentinel. At least
// one of Name, Aliases or ISO 3166-2 must be present, and ISO 3166-2, when
// present, must have a Country equal to the ISO 3166-1 of this subdivision's
// Country.
func (this CountrySubdivision) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errSubdivisionIdFn("%w", err))
	}

	if this.Name.Empty() && this.Aliases.Empty() && this.ISO31662.Empty() {
		errs = append(errs, errSubdivisionRequiredFn(""))
	}

	if err := this.Country.Validate(); err != nil {
		errs = append(errs, errSubdivisionCountryFn("%w", err))
	}

	if this.Name.Defined() {
		if err := subdivisionNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errSubdivisionNameFn("%w", err))
		}
	}

	if this.Aliases.Defined() {
		aliases := this.Aliases.Get()

		if err := subdivisionAliasesValidation.Validate(aliases); err != nil {
			errs = append(errs, errSubdivisionAliasesFn("%w", err))
		}

		seen := map[string]int{}

		for i, alias := range aliases {
			if j, ok := seen[alias]; ok {
				errs = append(errs, errSubdivisionAliasesFn("[%d] %q repeats [%d]", i, alias, j))
			} else {
				seen[alias] = i
			}
		}
	}

	if this.SubdivisionName.Defined() {
		if err := subdivisionKindValidation.Validate(this.SubdivisionName.Get()); err != nil {
			errs = append(errs, errSubdivisionKindFn("%w", err))
		}
	}

	if this.ISO31662.Defined() {
		entry := this.ISO31662.Get()

		if err := entry.Validate(); err != nil {
			errs = append(errs, errSubdivisionISO31662Fn("%w", err))
		}

		if this.Country.ISO3166.Defined() && entry.Country.Alpha2Code != this.Country.ISO3166.Get().Alpha2Code {
			errs = append(errs, errSubdivisionISO31662Fn("country %q differs from the subdivision's country %q", entry.Country.Alpha2Code, this.Country.ISO3166.Get().Alpha2Code))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CountrySubdivision) MarshalJSON() ([]byte, error) {
	type alias CountrySubdivision
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountrySubdivision. The receiver is unchanged on error or JSON null.
func (this *CountrySubdivision) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CountrySubdivision
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	subdivision := CountrySubdivision(decoded)

	if err := subdivision.Validate(); err != nil {
		return err
	}

	*this = subdivision
	return nil
}

// NewCountrySubdivision returns a validated CountrySubdivision with a new ID.
// Pass optioner.None for any part that is not present.
func NewCountrySubdivision(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	subdivisionName optioner.Option[string],
	country Country,
	iso optioner.Option[iso_3166_2.ISO31662],
) (CountrySubdivision, error) {
	subdivision := CountrySubdivision{
		Id:              id.Random(),
		Name:            name,
		Aliases:         aliases,
		SubdivisionName: subdivisionName,
		Country:         country,
		ISO31662:        iso,
	}

	if err := subdivision.Validate(); err != nil {
		return CountrySubdivision{}, err
	}

	return subdivision, nil
}

// MustNewCountrySubdivision is like NewCountrySubdivision but panics if the
// CountrySubdivision is invalid.
func MustNewCountrySubdivision(
	name optioner.Option[string],
	aliases optioner.Option[[]string],
	subdivisionName optioner.Option[string],
	country Country,
	iso optioner.Option[iso_3166_2.ISO31662],
) CountrySubdivision {
	subdivision, err := NewCountrySubdivision(name, aliases, subdivisionName, country, iso)

	if err != nil {
		panic(err)
	}

	return subdivision
}
