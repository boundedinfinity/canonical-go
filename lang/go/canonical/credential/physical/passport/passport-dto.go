package passport

// Source of truth: canonical-entities/docs/credential/physical/passport.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// PassportDto is the data transfer object for Passport. Issuing Country holds
// the ID of the country.Country record instead of the record.
type PassportDto struct {
	Id             id.ID                           `json:"id"`
	Number         string                          `json:"number"`
	IssuingCountry id.ID                           `json:"issuing-country"`
	IssuedDate     optioner.Option[modeltime.Date] `json:"issued-date,omitzero"`
	ExpiryDate     optioner.Option[modeltime.Date] `json:"expiry-date,omitzero"`
}

// Validate applies the Passport rules, with Issuing Country checked as an ID.
func (this PassportDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := numberValidation.Validate(this.Number); err != nil {
		errs = append(errs, errNumberFn("%w", err))
	}

	if err := this.IssuingCountry.Validate(); err != nil {
		errs = append(errs, errCountryFn("%w", err))
	}

	if this.IssuedDate.Defined() {
		if err := this.IssuedDate.Get().Validate(); err != nil {
			errs = append(errs, errDatesFn("issued-date: %w", err))
		}
	}

	if this.ExpiryDate.Defined() {
		if err := this.ExpiryDate.Get().Validate(); err != nil {
			errs = append(errs, errDatesFn("expiry-date: %w", err))
		}
	}

	if this.IssuedDate.Defined() && this.ExpiryDate.Defined() {
		if this.ExpiryDate.Get().Compare(this.IssuedDate.Get()) < 0 {
			errs = append(errs, errDatesFn("expiry-date %s is before issued-date %s",
				this.ExpiryDate.Get(), this.IssuedDate.Get()))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PassportDto) MarshalJSON() ([]byte, error) {
	type alias PassportDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PassportDto. The receiver is unchanged on error or JSON null.
func (this *PassportDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PassportDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PassportDto(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// ToDto converts the Passport to its DTO, replacing the issuing country with
// its ID.
func (this Passport) ToDto() PassportDto {
	return PassportDto{
		Id:             this.Id,
		Number:         this.Number,
		IssuingCountry: this.IssuingCountry.Id,
		IssuedDate:     this.IssuedDate,
		ExpiryDate:     this.ExpiryDate,
	}
}

// ToModel resolves Issuing Country and returns the validated Passport.
func (this PassportDto) ToModel(countries resolve.Resolver[id.ID, country.Country]) (Passport, error) {
	country, err := resolve.One(countries, this.IssuingCountry)

	if err != nil {
		return Passport{}, err
	}

	value := Passport{
		Id:             this.Id,
		Number:         this.Number,
		IssuingCountry: country,
		IssuedDate:     this.IssuedDate,
		ExpiryDate:     this.ExpiryDate,
	}

	if err := value.Validate(); err != nil {
		return Passport{}, err
	}

	return value, nil
}
