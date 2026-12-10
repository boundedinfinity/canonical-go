package icao_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/icao"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_LocationIndicator(t *testing.T) {
	actual := icao.MustNew("EGLL", "London Heathrow Airport")
	assert.NoError(t, actual.Validate())

	assert.ErrorIs(t, icao.LocationIndicator{Code: "egl", AirportName: "x"}.Validate(), icao.ErrCode)
	assert.ErrorIs(t, icao.LocationIndicator{Code: "EGLL"}.Validate(), icao.ErrName)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded icao.LocationIndicator
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	require.NotEmpty(t, icao.LocationIndicators)
	seen := map[string]int{}

	for i, code := range icao.LocationIndicators {
		assert.NoError(t, code.Validate())

		if j, ok := seen[code.Code]; ok {
			t.Fatalf("code %q repeats [%d]", code.Code, j)
		}
		seen[code.Code] = i
	}
}
