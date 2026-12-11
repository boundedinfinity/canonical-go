package hl7_administrative_gender_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dataFile = "hl7-administrative-gender.json"

// Test_embedded_data_matches_canonical_entities fails when the embedded copy
// diverges from the spec's dataset. Regenerate it with
// `go generate ./lang/go/canonical/specification/...`.
func Test_data_loads(t *testing.T) {
	genders := hl7_administrative_gender.HL7AdministrativeGenders

	require.Len(t, genders, 4)

	names := map[string]string{}

	for _, gender := range genders {
		assert.NoError(t, gender.Validate(), gender.Code)
		assert.False(t, gender.Id.IsZero(), gender.Code)

		_, seen := names[gender.Code]
		assert.False(t, seen, "duplicate code %q", gender.Code)
		names[gender.Code] = gender.Name
	}

	assert.Equal(t, map[string]string{
		"male":    "Male",
		"female":  "Female",
		"other":   "Other",
		"unknown": "Unknown",
	}, names)
}
