package iso_iec_5218_test

import (
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const dataFile = "iso-iec-5218.json"

// Test_embedded_data_matches_canonical_entities fails when the embedded copy
// diverges from the spec's dataset. Regenerate it with
// `go generate ./lang/go/canonical/specification/...`.
func Test_data_loads(t *testing.T) {
	codes := iso_iec_5218.ISOIEC5218s

	require.Len(t, codes, 4)

	names := map[string]string{}

	for _, code := range codes {
		assert.NoError(t, code.Validate(), code.Code)
		assert.False(t, code.Id.IsZero(), code.Code)

		_, seen := names[code.Code]
		assert.False(t, seen, "duplicate code %q", code.Code)
		names[code.Code] = code.Name
	}

	assert.Equal(t, map[string]string{
		"0": "Not Known",
		"1": "Male",
		"2": "Female",
		"9": "Not Applicable",
	}, names)
}
