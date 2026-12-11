package omb_spd_15_test

import (
	"encoding/json"
	omb_spd_15 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_embedded_data_matches_domain_model fails when the embedded copy drifts
// from the source of truth. Run `go generate ./lang/go/canonical/specification/omb/...`
// to refresh it.
func Test_data_matches_file(t *testing.T) {
	type row struct {
		Name       string `json:"name"`
		Definition string `json:"definition"`
	}

	var rows []row
	require.NoError(t, json.Unmarshal(omb_spd_15.OMBSPD15JSON, &rows))

	require.Len(t, rows, 7)
	require.Len(t, omb_spd_15.OMBSPD15s, len(rows))

	names := map[string]bool{}
	definitions := map[string]bool{}

	for i, category := range omb_spd_15.OMBSPD15s {
		assert.False(t, category.Id.IsZero(), "entry %d has a generated id", i)
		assert.Equal(t, rows[i].Name, category.Name)
		assert.Equal(t, rows[i].Definition, category.Definition)
		assert.NoError(t, category.Validate())

		assert.False(t, names[category.Name], "name %q is unique", category.Name)
		assert.False(t, definitions[category.Definition], "definition %q is unique", category.Definition)

		names[category.Name] = true
		definitions[category.Definition] = true
	}
}
