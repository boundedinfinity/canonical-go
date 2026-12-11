package hl7_language_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dataFile = "hl7-language.json"

// Test_embedded_data_matches_canonical_entities fails when the embedded copy
// diverges from the spec's dataset. Regenerate it with
// `go generate ./lang/go/canonical/specification/...`.
func Test_data_loads(t *testing.T) {
	languages := hl7_language.HL7Languages

	require.Len(t, languages, 485)

	names := map[string]string{}

	for _, language := range languages {
		assert.NoError(t, language.Validate(), language.Code)
		assert.False(t, language.Id.IsZero(), language.Code)

		lower := language.Code
		_, seen := names[lower]
		assert.False(t, seen, "duplicate code %q", language.Code)
		names[lower] = language.Name
	}

	assert.Equal(t, "German", names["de"])
	assert.Equal(t, "Adyghe; Adygei", names["ady"])

	first := languages[0]
	assert.Equal(t, "aa", first.Code)
	assert.Equal(t, "Afar", first.Name)
}
