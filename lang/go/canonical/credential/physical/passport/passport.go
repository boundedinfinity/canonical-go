// Package passport implements the Passport entity.
//
// Source of truth: canonical-entities/docs/credential/physical/passport.md
package passport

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
	numberValidation = validation.String[string]("number").Min(1).Max(20)

	// ErrInvalid is wrapped by every Passport validation error.
	ErrInvalid = errorer.New("invalid passport")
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

// Passport is a passport issued by a country, identified by the number printed
// on it.
type Passport struct {
	Id             id.ID                           `json:"id"`
	Number         string                          `json:"number"`
	IssuingCountry country.Country                 `json:"issuing-country"`
	IssuedDate     optioner.Option[modeltime.Date] `json:"issued-date,omitzero"`
	ExpiryDate     optioner.Option[modeltime.Date] `json:"expiry-date,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. When both dates are
// present, the expiry date must not be before the issued date.
func (this Passport) Validate() error {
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
func (this Passport) MarshalJSON() ([]byte, error) {
	type alias Passport
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Passport.
// The receiver is unchanged on error or JSON null.
func (this *Passport) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Passport
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := Passport(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated Passport with a new ID.
func New(number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) (Passport, error) {
	return Create(id.Random(), number, issuingCountry, issuedDate, expiryDate)
}

// Create returns a validated Passport with the given ID.
func Create(identifier id.ID, number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) (Passport, error) {
	value := Passport{
		Id:             identifier,
		Number:         number,
		IssuingCountry: issuingCountry,
		IssuedDate:     issuedDate,
		ExpiryDate:     expiryDate,
	}

	if err := value.Validate(); err != nil {
		return Passport{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the Passport is invalid.
func MustNew(number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) Passport {
	value, err := New(number, issuingCountry, issuedDate, expiryDate)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the Passport is invalid.
func MustCreate(identifier id.ID, number string, issuingCountry country.Country, issuedDate, expiryDate optioner.Option[modeltime.Date]) Passport {
	value, err := Create(identifier, number, issuingCountry, issuedDate, expiryDate)

	if err != nil {
		panic(err)
	}

	return value
}
