package iso85591_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-8559-1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ISO85591_Validate(t *testing.T) {
	valid := iso85591.ISO85591{Id: id.Random(), Name: "Waist girth"}

	assert.NoError(t, valid.Validate())
	assert.ErrorIs(t, iso85591.ISO85591{Id: id.Random(), Name: ""}.Validate(), iso85591.ErrName)
	assert.ErrorIs(t, iso85591.ISO85591{Id: id.Random(), Name: "Not a measurement"}.Validate(), iso85591.ErrName)
}

func Test_ISO85591_JSON_and_data(t *testing.T) {
	actual := validMeasurement(t)

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded iso85591.ISO85591
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	require.NotEmpty(t, iso85591.ISO85591s)
	seen := map[string]int{}

	for i, measurement := range iso85591.ISO85591s {
		assert.NoError(t, measurement.Validate())
		if j, ok := seen[measurement.Name]; ok {
			t.Fatalf("name %q repeats [%d]", measurement.Name, j)
		}
		seen[measurement.Name] = i
	}
}

func validMeasurement(t *testing.T) iso85591.ISO85591 {
	t.Helper()
	require.NotEmpty(t, iso85591.ISO85591s)
	return iso85591.ISO85591s[0]
}
