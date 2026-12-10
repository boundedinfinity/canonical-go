package cellular_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/phone/cellular"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_DuplexMode_Validate(t *testing.T) {
	assert.NoError(t, cellular.MustNew("FDD", "Frequency Division Duplex").Validate())
	assert.ErrorIs(t, cellular.DuplexMode{Abbreviation: "XYZ", Name: "Frequency Division Duplex"}.Validate(), cellular.ErrAbbreviation)
	assert.ErrorIs(t, cellular.DuplexMode{Abbreviation: "FDD", Name: "Time Division Duplex"}.Validate(), cellular.ErrPairing)
}

func Test_DuplexMode_data_and_JSON(t *testing.T) {
	require.NotEmpty(t, cellular.DuplexModes)

	seen := map[string]int{}

	for i, mode := range cellular.DuplexModes {
		assert.NoError(t, mode.Validate())

		if j, ok := seen[mode.Abbreviation]; ok {
			t.Fatalf("abbreviation %q repeats [%d]", mode.Abbreviation, j)
		}
		seen[mode.Abbreviation] = i
	}

	actual := cellular.DuplexModes[0]
	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.Equal(t, `"`+actual.Abbreviation+`"`, string(raw))

	var decoded cellular.DuplexMode
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"XYZ"`), &decoded), cellular.ErrAbbreviation)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
