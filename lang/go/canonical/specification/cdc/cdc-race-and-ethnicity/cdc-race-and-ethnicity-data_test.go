package cdc_race_and_ethnicity_test

import (
	"encoding/json"
	cdc_race_and_ethnicity "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_embedded_data_matches_domain_model fails when the embedded copy drifts
// from the source of truth. Run `go generate ./lang/go/canonical/specification/cdc/...`
// to refresh it.
func Test_data_matches_file(t *testing.T) {
	type row struct {
		Code   string `json:"code"`
		Name   string `json:"name"`
		Parent string `json:"parent"`
	}

	var rows []row
	require.NoError(t, json.Unmarshal(cdc_race_and_ethnicity.CDCRaceAndEthnicityJSON, &rows))

	require.Len(t, rows, 43)
	require.Len(t, cdc_race_and_ethnicity.CDCRaceAndEthnicities, len(rows))

	codes := map[string]bool{}

	for i, race := range cdc_race_and_ethnicity.CDCRaceAndEthnicities {
		assert.False(t, race.Id.IsZero(), "entry %d has a generated id", i)
		assert.Equal(t, rows[i].Code, race.Code)
		assert.Equal(t, rows[i].Name, race.Name)
		assert.Equal(t, rows[i].Parent, race.ParentCode.OrElse(""))
		assert.NoError(t, race.Validate())
		assert.False(t, codes[race.Code], "code %q is unique", race.Code)

		codes[race.Code] = true
	}

	// Every parent names a code in the same file, so the data forms a tree.
	for _, race := range cdc_race_and_ethnicity.CDCRaceAndEthnicities {
		if parent := race.ParentCode.OrElse(""); parent != "" {
			assert.True(t, codes[parent], "parent %q of %q is a code in the file", parent, race.Code)
		}
	}
}
