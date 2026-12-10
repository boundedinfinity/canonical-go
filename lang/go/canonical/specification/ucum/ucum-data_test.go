package ucum_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/ucum"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_embedded_data_matches_canonical_entities fails when the embedded copy
// drifts from the source of truth. Run `go generate ./lang/go/canonical/specification/...`
// to refresh it.
func Test_data_loads(t *testing.T) {
	require.NotEmpty(t, ucum.UCUMJSON)
	assert.Len(t, ucum.UCUMs, 167)

	seen := map[string]bool{}

	for _, unit := range ucum.UCUMs {
		assert.NoError(t, unit.Validate(), unit.Code)
		assert.False(t, unit.Id.IsZero(), unit.Code)

		assert.False(t, seen[unit.Code], "duplicate code %q", unit.Code)
		seen[unit.Code] = true

		assert.True(t, unit.SIValue.Defined() != unit.SIRatio.Defined(), "%s: exactly one SI equivalent", unit.Code)
	}
}

func Test_data_loads_pi_multiple(t *testing.T) {
	var degree ucum.UCUM

	for _, unit := range ucum.UCUMs {
		if unit.Code == "deg" {
			degree = unit
		}
	}

	require.False(t, degree.Id.IsZero())
	require.True(t, degree.PiMultiple.Defined())
	assert.True(t, degree.PiMultiple.Get())
	assert.Equal(t, "1/180", degree.SIRatio.Get())
}
