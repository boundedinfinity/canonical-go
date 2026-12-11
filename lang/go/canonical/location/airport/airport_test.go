package airport_test

import (
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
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
	countryValue := country.MustNew(optioner.Some("United Kingdom"), optioner.None[[]string](), optioner.None[iso_3166.ISO3166](), optioner.None[cc.CountryCode]())
	iataCode := iata.MustNew("LHR", "London Heathrow Airport")
	icaoCode := icao.MustNew("EGLL", "London Heathrow Airport")
	coordinate := geographic_coordinate.MustParse("geo:51.4775,-0.4614")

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

	countries := resolve.Func[id.ID, country.Country](func(id.ID) (country.Country, error) { return countryValue, nil })
	units := resolve.Func[id.ID, length.LengthUnit](func(id.ID) (length.LengthUnit, error) { return length.LengthUnit{}, nil })
	iataCodes := resolve.Func[id.ID, iata.AirportCode](func(id.ID) (iata.AirportCode, error) { return iataCode, nil })
	icaoCodes := resolve.Func[id.ID, icao.LocationIndicator](func(id.ID) (icao.LocationIndicator, error) { return icaoCode, nil })

	model, err := dto.ToModel(countries, units, iataCodes, icaoCodes)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
