// Package airport implements the Airport model.
//
// Source of truth: canonical-entities/docs/location/airport/airport.md
package airport

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/geographic-coordinate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iata"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/icao"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation = validation.String[string]("name").Min(1).Max(200)

	// ErrInvalid is wrapped by every Airport validation error.
	ErrInvalid              = errorer.New("invalid airport")
	ErrName                 = errorer.New("name")
	ErrCountry              = errorer.New("country")
	ErrGeographicCoordinate = errorer.New("geographic-coordinate")
	ErrIATA                 = errorer.New("iata-airport-code")
	ErrICAO                 = errorer.New("icao-location-indicator")

	errIdFn      = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn    = errorer.Func(ErrInvalid, ErrName)
	errCountryFn = errorer.Func(ErrInvalid, ErrCountry)
	errGeoFn     = errorer.Func(ErrInvalid, ErrGeographicCoordinate)
	errIATAFn    = errorer.Func(ErrInvalid, ErrIATA)
	errICAOFn    = errorer.Func(ErrInvalid, ErrICAO)
)

// Airport is a physical airport, identified by its name and the country it
// sits in, with optional coordinates and IATA and ICAO codes.
type Airport struct {
	Id                   id.ID                                                       `json:"id"`
	Name                 string                                                      `json:"name"`
	Country              country.Country                                             `json:"country"`
	GeographicCoordinate optioner.Option[geographic_coordinate.GeographicCoordinate] `json:"geographic-coordinate,omitzero"`
	IATA                 optioner.Option[iata.AirportCode]                           `json:"iata-airport-code,omitzero"`
	ICAO                 optioner.Option[icao.LocationIndicator]                     `json:"icao-location-indicator,omitzero"`
}

// Validate checks every field and returns all failures joined together.
func (this Airport) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if err := this.Country.Validate(); err != nil {
		errs = append(errs, errCountryFn("%w", err))
	}

	if this.GeographicCoordinate.Defined() {
		if err := this.GeographicCoordinate.Get().Validate(); err != nil {
			errs = append(errs, errGeoFn("%w", err))
		}
	}

	if this.IATA.Defined() {
		if err := this.IATA.Get().Validate(); err != nil {
			errs = append(errs, errIATAFn("%w", err))
		}
	}

	if this.ICAO.Defined() {
		if err := this.ICAO.Get().Validate(); err != nil {
			errs = append(errs, errICAOFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Airport) MarshalJSON() ([]byte, error) {
	type alias Airport
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Airport.
func (this *Airport) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Airport
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	airport := Airport(decoded)

	if err := airport.Validate(); err != nil {
		return err
	}

	*this = airport
	return nil
}

// New returns a validated Airport with a new ID.
func New(name string, countryValue country.Country, coordinate optioner.Option[geographic_coordinate.GeographicCoordinate], iataCode optioner.Option[iata.AirportCode], icaoCode optioner.Option[icao.LocationIndicator]) (Airport, error) {
	airport := Airport{
		Id:                   id.Random(),
		Name:                 name,
		Country:              countryValue,
		GeographicCoordinate: coordinate,
		IATA:                 iataCode,
		ICAO:                 icaoCode,
	}

	if err := airport.Validate(); err != nil {
		return Airport{}, err
	}

	return airport, nil
}

// MustNew is like New but panics if the Airport is invalid.
func MustNew(name string, countryValue country.Country, coordinate optioner.Option[geographic_coordinate.GeographicCoordinate], iataCode optioner.Option[iata.AirportCode], icaoCode optioner.Option[icao.LocationIndicator]) Airport {
	airport, err := New(name, countryValue, coordinate, iataCode, icaoCode)

	if err != nil {
		panic(err)
	}

	return airport
}
