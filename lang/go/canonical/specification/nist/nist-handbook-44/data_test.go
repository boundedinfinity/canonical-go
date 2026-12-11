package nist_handbook_44_test

import (
	"testing"

	nist_handbook_44 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_embedded_data_matches_canonical_entities fails when the embedded copy
// drifts from the source of truth. Run `go generate ./lang/go/canonical/specification/...`
// to refresh it.
func Test_data_loads(t *testing.T) {
	require.NotEmpty(t, nist_handbook_44.NISTHandbook44JSON)
	assert.Len(t, nist_handbook_44.NISTHandbook44s, 108)

	seen := map[string]bool{}

	for _, unit := range nist_handbook_44.NISTHandbook44s {
		assert.NoError(t, unit.Validate(), unit.Name)
		assert.False(t, unit.Id.IsZero(), unit.Name)

		assert.False(t, seen[unit.Name], "duplicate name %q", unit.Name)
		seen[unit.Name] = true

		assert.True(t, unit.SIValue.Defined() != unit.SIRatio.Defined(), "%s: exactly one SI equivalent", unit.Name)
	}
}

func Test_data_loads_lookups(t *testing.T) {
	var pound nist_handbook_44.NISTHandbook44

	for _, unit := range nist_handbook_44.NISTHandbook44s {
		if unit.Name == "avoirdupois pound" {
			pound = unit
		}
	}

	require.False(t, pound.Id.IsZero())
	assert.Equal(t, "lb", pound.Abbreviations.Get()[0])
	assert.Equal(t, 0.45359237, pound.SIValue.Get())
}
