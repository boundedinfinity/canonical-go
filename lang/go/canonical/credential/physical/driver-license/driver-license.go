// Package driver_license implements the Driver License entity.
//
// Source of truth: canonical-entities/docs/credential/physical/driver-license.md
package driver_license

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	modeltime "github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	numberValidation = validation.String[string]("number").Min(1).Max(30)

	// ErrInvalid is wrapped by every DriverLicense validation error.
	ErrInvalid = errorer.New("invalid driver license")
	// ErrId aliases id.ErrInvalid.
	ErrId      = id.ErrInvalid
	ErrNumber  = errorer.New("number")
	ErrCountry = errorer.New("issuing country")
	ErrDates   = errorer.New("issued and expiry dates")

	errIdFn      = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNumberFn  = errorer.Func(ErrInvalid, ErrNumber)
	errCountryFn = errorer.Func(ErrInvalid, ErrCountry)
	errDatesFn   = errorer.Func(ErrInvalid, ErrDates)
)

// DriverLicense is a driver's license issued by a country, identified by the
// number printed on it.
type DriverLicense struct {
	Id             id.ID                           `json:"id"`
	Number         string                          `json:"number"`
	IssuingCountry country.Country                 `json:"issuing-country"`
	IssuedDate     optioner.Option[modeltime.Date] `json:"issued-date,omitzero"`
	ExpiryDate     optioner.Option[modeltime.Date] `json:"expiry-date,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. When both dates are
// present, the expiry date must not be before the issued date.
func (this DriverLicense) Validate() error {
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
func (this DriverLicense) MarshalJSON() ([]byte, error) {
	type alias DriverLicense
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DriverLicense. The receiver is unchanged on error or JSON null.
func (this *DriverLicense) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DriverLicense
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := DriverLicense(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated DriverLicense with a new ID.
func New(number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) (DriverLicense, error) {
	return Create(id.Random(), number, issuingCountry, issuedDate, expiryDate)
}

// Create returns a validated DriverLicense with the given ID.
func Create(identifier id.ID, number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) (DriverLicense, error) {
	value := DriverLicense{
		Id:             identifier,
		Number:         number,
		IssuingCountry: issuingCountry,
		IssuedDate:     issuedDate,
		ExpiryDate:     expiryDate,
	}

	if err := value.Validate(); err != nil {
		return DriverLicense{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the DriverLicense is invalid.
func MustNew(number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) DriverLicense {
	value, err := New(number, issuingCountry, issuedDate, expiryDate)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the DriverLicense is invalid.
func MustCreate(identifier id.ID, number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) DriverLicense {
	value, err := Create(identifier, number, issuingCountry, issuedDate, expiryDate)

	if err != nil {
		panic(err)
	}

	return value
}
