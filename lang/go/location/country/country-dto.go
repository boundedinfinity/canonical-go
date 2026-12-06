package country

// Source of truth: domain-model/location/country/country.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
	"fmt"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// iso3166Validation checks the DTO's Iso3166, the Country Code's Alpha2
// natural key.
var iso3166Validation = validation.String[string]("iso-3166").Match(regexp.MustCompile(`^[A-Z]{2}$`))

// CountryDto is the data transfer object for Country. Iso3166 holds the
// country code's Alpha2 (its natural key) instead of the country code itself.
type CountryDto struct {
	Id      id.ID                     `json:"id"`
	Name    string                    `json:"name"`
	Aliases optioner.Option[[]string] `json:"aliases,omitzero"`
	Iso3166 string                    `json:"iso-3166"`
}

// Validate applies the Country rules, with Iso3166 checked as an Alpha2.
// Each failure wraps ErrInvalid and the field's sentinel (ErrName, etc.).
func (this CountryDto) Validate() error {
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

	if err := iso3166Validation.Validate(this.Iso3166); err != nil {
		errs = append(errs, errIso3166Fn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CountryDto) MarshalJSON() ([]byte, error) {
	type alias CountryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountryDto. A JSON null leaves the CountryDto unchanged.
func (this *CountryDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CountryDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CountryDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Iso3166 and returns the validated Country.
// iso3166.CountryCodes is a resolver for the ISO 3166 data set.
// A resolution failure wraps resolver.ErrResolve.
func (this CountryDto) ToModel(codes resolver.Resolver[string, iso3166.CountryCode]) (Country, error) {
	if err := this.Validate(); err != nil {
		return Country{}, err
	}

	code, err := resolver.One(codes, this.Iso3166)

	if err != nil {
		return Country{}, fmt.Errorf("iso-3166 %w", err)
	}

	country := Country{
		Id:      this.Id,
		Name:    this.Name,
		Aliases: this.Aliases,
		Iso3166: code,
	}

	if err := country.Validate(); err != nil {
		return Country{}, err
	}

	return country, nil
}

// ToDto returns the CountryDto for this Country.
func (this Country) ToDto() CountryDto {
	return CountryDto{
		Id:      this.Id,
		Name:    this.Name,
		Aliases: this.Aliases,
		Iso3166: this.Iso3166.Alpha2,
	}
}
