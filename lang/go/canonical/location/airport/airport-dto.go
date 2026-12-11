package airport

// Source of truth: canonical-entities/docs/location/airport/airport.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	geographic_coordinate "github.com/boundedinfinity/canonical-go/lang/go/canonical/location/geographic-coordinate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iata"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/icao"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// AirportDto holds every reference as an ID: the country, the geographic
// coordinate's accuracy unit (through its own DTO), and the IATA and ICAO codes.
type AirportDto struct {
	Id                   id.ID                                                          `json:"id"`
	Name                 string                                                         `json:"name"`
	Country              id.ID                                                          `json:"country"`
	GeographicCoordinate optioner.Option[geographic_coordinate.GeographicCoordinateDto] `json:"geographic-coordinate,omitzero"`
	IATA                 optioner.Option[id.ID]                                         `json:"iata-airport-code,omitzero"`
	ICAO                 optioner.Option[id.ID]                                         `json:"icao-location-indicator,omitzero"`
}

// Validate applies the Airport rules, checking each reference as an ID.
func (this AirportDto) Validate() error {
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
func (this AirportDto) MarshalJSON() ([]byte, error) {
	type alias AirportDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded DTO.
func (this *AirportDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AirportDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AirportDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves the references, in field order: the country, the geographic
// coordinate's length unit, then the IATA and ICAO codes.
func (this AirportDto) ToModel(
	countries resolve.Resolver[id.ID, country.Country],
	units resolve.Resolver[id.ID, length.LengthUnit],
	iataCodes resolve.Resolver[id.ID, iata.AirportCode],
	icaoCodes resolve.Resolver[id.ID, icao.LocationIndicator],
) (Airport, error) {
	resolvedCountry, err := resolve.One(countries, this.Country)

	if err != nil {
		return Airport{}, err
	}

	airport := Airport{
		Id:                   this.Id,
		Name:                 this.Name,
		Country:              resolvedCountry,
		GeographicCoordinate: optioner.None[geographic_coordinate.GeographicCoordinate](),
		IATA:                 optioner.None[iata.AirportCode](),
		ICAO:                 optioner.None[icao.LocationIndicator](),
	}

	if this.GeographicCoordinate.Defined() {
		coordinate, err := this.GeographicCoordinate.Get().ToModel(units)

		if err != nil {
			return Airport{}, err
		}

		airport.GeographicCoordinate = optioner.Some(coordinate)
	}

	if this.IATA.Defined() {
		code, err := resolve.One(iataCodes, this.IATA.Get())

		if err != nil {
			return Airport{}, err
		}

		airport.IATA = optioner.Some(code)
	}

	if this.ICAO.Defined() {
		code, err := resolve.One(icaoCodes, this.ICAO.Get())

		if err != nil {
			return Airport{}, err
		}

		airport.ICAO = optioner.Some(code)
	}

	if err := airport.Validate(); err != nil {
		return Airport{}, err
	}

	return airport, nil
}

// ToDto returns the AirportDto for this Airport.
func (this Airport) ToDto() AirportDto {
	dto := AirportDto{
		Id:                   this.Id,
		Name:                 this.Name,
		Country:              this.Country.Id,
		GeographicCoordinate: optioner.None[geographic_coordinate.GeographicCoordinateDto](),
		IATA:                 optioner.None[id.ID](),
		ICAO:                 optioner.None[id.ID](),
	}

	if this.GeographicCoordinate.Defined() {
		dto.GeographicCoordinate = optioner.Some(this.GeographicCoordinate.Get().ToDto())
	}

	if this.IATA.Defined() {
		dto.IATA = optioner.Some(this.IATA.Get().Id)
	}

	if this.ICAO.Defined() {
		dto.ICAO = optioner.Some(this.ICAO.Get().Id)
	}

	return dto
}
