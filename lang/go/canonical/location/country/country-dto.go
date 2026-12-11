package country

// Source of truth: canonical-entities/docs/location/country/country.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"regexp"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	cc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var iso3166Alpha2Validation = validation.String[string]("iso-3166-1").Match(regexp.MustCompile(`^[A-Z]{2}$`))

// CountryDto is the data transfer object for Country. ISO3166 holds the Alpha-2
// code (the natural key of iso_3166.ISO3166); Commonwealth holds the ID of
// the Commonwealth Sport CountryCode.
type CountryDto struct {
	Id           id.ID                     `json:"id"`
	Name         optioner.Option[string]   `json:"name,omitzero"`
	Aliases      optioner.Option[[]string] `json:"aliases,omitzero"`
	ISO3166      optioner.Option[string]   `json:"iso-3166-1,omitzero"`
	Commonwealth optioner.Option[id.ID]    `json:"commonwealth-sport-country-code,omitzero"`
}

// Validate checks the Country rules, with the ISO 3166-1 code checked as an
// alpha-2 code and the Commonwealth entry as an ID. Each failure wraps
// ErrInvalid and the field's sentinel.
func (this CountryDto) Validate() error {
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
		if err := iso3166Alpha2Validation.Validate(this.ISO3166.Get()); err != nil {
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
func (this CountryDto) MarshalJSON() ([]byte, error) {
	type alias CountryDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountryDto. The receiver is unchanged on error or JSON null.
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

// ToModel resolves ISO3166 and Commonwealth and returns the validated Country.
// Every resolution failure is reported and wraps resolve.ErrResolve. A
// resolver is only called when its field is present, so it may be nil
// otherwise.
func (this CountryDto) ToModel(
	codes resolve.Resolver[string, iso_3166.ISO3166],
	commonwealth resolve.Resolver[id.ID, cc.CountryCode],
) (Country, error) {
	if err := this.Validate(); err != nil {
		return Country{}, err
	}

	var errs []error

	isoEntry, err := resolve.Option(codes, this.ISO3166)

	if err != nil {
		errs = append(errs, fmt.Errorf("iso-3166-1 %w", err))
	}

	commonwealthEntry, err := resolve.Option(commonwealth, this.Commonwealth)

	if err != nil {
		errs = append(errs, fmt.Errorf("commonwealth-sport-country-code %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Country{}, err
	}

	country := Country{
		Id:           this.Id,
		Name:         this.Name,
		Aliases:      this.Aliases,
		ISO3166:      isoEntry,
		Commonwealth: commonwealthEntry,
	}

	if err := country.Validate(); err != nil {
		return Country{}, err
	}

	return country, nil
}

// ToDto returns the CountryDto for this Country.
func (this Country) ToDto() CountryDto {
	return CountryDto{
		Id:           this.Id,
		Name:         this.Name,
		Aliases:      this.Aliases,
		ISO3166:      optioner.Map(this.ISO3166, func(code iso_3166.ISO3166) string { return code.Alpha2Code }),
		Commonwealth: optioner.Map(this.Commonwealth, func(code cc.CountryCode) id.ID { return code.Id }),
	}
}
