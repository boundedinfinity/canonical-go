package country

// Source of truth: canonical-entities/docs/location/country/country-subdivision.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// CountrySubdivisionDto is the data transfer object for CountrySubdivision.
// Country and ISO31662 hold the IDs of the Country and ISO31662 records
// instead of the records.
type CountrySubdivisionDto struct {
	Id              id.ID                     `json:"id"`
	Name            optioner.Option[string]   `json:"name,omitzero"`
	Aliases         optioner.Option[[]string] `json:"aliases,omitzero"`
	SubdivisionName optioner.Option[string]   `json:"subdivision-name,omitzero"`
	Country         id.ID                     `json:"country"`
	ISO31662        optioner.Option[id.ID]    `json:"iso-3166-2,omitzero"`
}

// Validate applies the CountrySubdivision rules, with Country and ISO 3166-2
// checked as IDs. The cross-field country rule can only be checked after the
// references are resolved, in ToModel.
func (this CountrySubdivisionDto) Validate() error {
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
		if err := subdivisionAliasesValidation.Validate(this.Aliases.Get()); err != nil {
			errs = append(errs, errSubdivisionAliasesFn("%w", err))
		}
	}

	if this.SubdivisionName.Defined() {
		if err := subdivisionKindValidation.Validate(this.SubdivisionName.Get()); err != nil {
			errs = append(errs, errSubdivisionKindFn("%w", err))
		}
	}

	if this.ISO31662.Defined() {
		if err := this.ISO31662.Get().Validate(); err != nil {
			errs = append(errs, errSubdivisionISO31662Fn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this CountrySubdivisionDto) MarshalJSON() ([]byte, error) {
	type alias CountrySubdivisionDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// CountrySubdivisionDto. The receiver is unchanged on error or JSON null.
func (this *CountrySubdivisionDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias CountrySubdivisionDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := CountrySubdivisionDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Country and ISO31662, then checks the cross-field country
// rule and validates the rebuilt CountrySubdivision. Every resolution failure
// is reported and wraps resolve.ErrResolve. A resolver is only called when its
// field is present, so the ISO resolver may be nil otherwise.
func (this CountrySubdivisionDto) ToModel(
	countries resolve.Resolver[id.ID, Country],
	isoEntries resolve.Resolver[id.ID, iso_3166_2.ISO31662],
) (CountrySubdivision, error) {
	if err := this.Validate(); err != nil {
		return CountrySubdivision{}, err
	}

	var errs []error

	country, err := resolve.One(countries, this.Country)

	if err != nil {
		errs = append(errs, fmt.Errorf("country %w", err))
	}

	isoEntry, err := resolve.Option(isoEntries, this.ISO31662)

	if err != nil {
		errs = append(errs, fmt.Errorf("iso-3166-2 %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return CountrySubdivision{}, err
	}

	subdivision := CountrySubdivision{
		Id:              this.Id,
		Name:            this.Name,
		Aliases:         this.Aliases,
		SubdivisionName: this.SubdivisionName,
		Country:         country,
		ISO31662:        isoEntry,
	}

	if err := subdivision.Validate(); err != nil {
		return CountrySubdivision{}, err
	}

	return subdivision, nil
}

// ToDto returns the CountrySubdivisionDto for this CountrySubdivision.
func (this CountrySubdivision) ToDto() CountrySubdivisionDto {
	return CountrySubdivisionDto{
		Id:              this.Id,
		Name:            this.Name,
		Aliases:         this.Aliases,
		SubdivisionName: this.SubdivisionName,
		Country:         this.Country.Id,
		ISO31662:        optioner.Map(this.ISO31662, func(entry iso_3166_2.ISO31662) id.ID { return entry.Id }),
	}
}
