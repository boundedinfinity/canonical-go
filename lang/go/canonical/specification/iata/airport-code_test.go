package iata_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iata"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_AirportCode(t *testing.T) {
	actual := iata.MustNew("LHR", "London Heathrow Airport")
	assert.NoError(t, actual.Validate())

	assert.ErrorIs(t, iata.AirportCode{Code: "lh", AirportName: "x"}.Validate(), iata.ErrCode)
	assert.ErrorIs(t, iata.AirportCode{Code: "LHR"}.Validate(), iata.ErrName)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded iata.AirportCode
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	require.NotEmpty(t, iata.AirportCodes)
	seen := map[string]int{}

	for i, code := range iata.AirportCodes {
		assert.NoError(t, code.Validate())

		if j, ok := seen[code.Code]; ok {
			t.Fatalf("code %q repeats [%d]", code.Code, j)
		}
		seen[code.Code] = i
	}
}
