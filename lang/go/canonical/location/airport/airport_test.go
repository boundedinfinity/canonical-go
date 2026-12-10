package airport_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/airport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/geographic-coordinate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	cc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iata"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/icao"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Airport_RoundTrip(t *testing.T) {
	countryValue := country.MustNew(optioner.Some("United Kingdom"), optioner.None[[]string](), optioner.None[iso3166.ISO3166](), optioner.None[cc.CountryCode]())
	iataCode := iata.MustNew("LHR", "London Heathrow Airport")
	icaoCode := icao.MustNew("EGLL", "London Heathrow Airport")
	coordinate := geographiccoordinate.MustParse("geo:51.4775,-0.4614")

	actual := airport.MustNew(
		"London Heathrow Airport",
		countryValue,
		optioner.Some(coordinate),
		optioner.Some(iataCode),
		optioner.Some(icaoCode),
	)

	assert.NoError(t, actual.Validate())
	assert.ErrorIs(t, airport.Airport{Name: "x"}.Validate(), airport.ErrCountry)

	dto := actual.ToDto()
	assert.Equal(t, countryValue.Id, dto.Country)

	countries := airport.Func[id.ID, country.Country](func(id.ID) (country.Country, error) { return countryValue, nil })
	units := airport.Func[id.ID, length.LengthUnit](func(id.ID) (length.LengthUnit, error) { return length.LengthUnit{}, nil })
	iataCodes := airport.Func[id.ID, iata.AirportCode](func(id.ID) (iata.AirportCode, error) { return iataCode, nil })
	icaoCodes := airport.Func[id.ID, icao.LocationIndicator](func(id.ID) (icao.LocationIndicator, error) { return icaoCode, nil })

	model, err := dto.ToModel(countries, units, iataCodes, icaoCodes)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
