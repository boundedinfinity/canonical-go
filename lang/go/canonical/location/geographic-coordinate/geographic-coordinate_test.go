package geographic_coordinate_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"math/big"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/geographic-coordinate"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/length"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_GeographicCoordinate_Validate(t *testing.T) {
	valid := geographic_coordinate.MustParse("geo:40.6892,-74.0445,93.5;u=5")
	assert.NoError(t, valid.Validate())
	assert.Equal(t, "geo:40.6892,-74.0445,93.5;u=5", valid.String())

	assert.ErrorIs(t, (geographic_coordinate.GeographicCoordinate{Latitude: 91}).Validate(), geographic_coordinate.ErrLatitude)
	assert.ErrorIs(t, (geographic_coordinate.GeographicCoordinate{Longitude: 181}).Validate(), geographic_coordinate.ErrLongitude)

	_, err := geographic_coordinate.Parse("40.6892,-74.0445")
	assert.ErrorIs(t, err, geographic_coordinate.ErrFormat)
}

func Test_GeographicCoordinate_Distance_JSON_DTO(t *testing.T) {
	london := geographic_coordinate.MustParse("geo:51.5074,-0.1278")
	newYork := geographic_coordinate.MustParse("geo:40.7128,-74.0060")

	distance := validDistance(t, newYork, london)
	metres, ok := actualMetres(distance)
	assert.True(t, ok)
	assert.InDelta(t, 5570000, metres, 20000)

	raw, err := json.Marshal(london)
	assert.NoError(t, err)
	assert.Equal(t, `"geo:51.5074,-0.1278"`, string(raw))

	var decoded geographic_coordinate.GeographicCoordinate
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, london, decoded)

	withAccuracy := geographic_coordinate.GeographicCoordinate{
		Latitude: 51.5074, Longitude: -0.1278,
		Altitude: optioner.None[float64](),
		Accuracy: optioner.Some(length.Length{Amount: 5, Unit: metre(t)}),
	}

	dto := withAccuracy.ToDto()
	assert.True(t, dto.Accuracy.Defined())

	unit := metre(t)
	units := resolve.Func[id.ID, length.LengthUnit](func(id.ID) (length.LengthUnit, error) { return unit, nil })
	model, err := dto.ToModel(units)
	assert.NoError(t, err)
	assert.Equal(t, withAccuracy, model)
}

func metre(t *testing.T) length.LengthUnit {
	t.Helper()

	for _, unit := range length.LengthUnits {
		if symbol, ok := unit.Symbol(); ok && symbol == "m" {
			return unit
		}
	}

	t.Fatal("no metre unit")

	return length.LengthUnit{}
}

func validDistance(t *testing.T, a, b geographic_coordinate.GeographicCoordinate) length.Length {
	t.Helper()

	distance := a.Distance(b)
	assert.NoError(t, distance.Validate())

	return distance
}

func actualMetres(l length.Length) (float64, bool) {
	metres, ok := l.Unit.Metres()

	if !ok {
		return 0, false
	}

	value, _ := new(big.Rat).SetFrac(metres.Num(), metres.Denom()).Float64()

	return value * l.Amount, true
}
