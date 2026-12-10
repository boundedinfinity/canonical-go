package time_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_TimeZone_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"iana", "America/Chicago", true},
		{"utc", "UTC", true},
		{"starts with digit", "1America/Chicago", false},
		{"bad characters", "America Chicago", false},
		{"not in database", "Not/AZone", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			tz, err := time.ParseTimeZone(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, tz.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidTimeZone)
			}
		})
	}
}

func Test_TimeZone_Name(t *testing.T) {
	tz, err := time.NewTimeZone("America/Chicago", "Central Time")
	assert.NoError(t, err)
	assert.Equal(t, "Central Time", tz.Name.Get())

	_, err = time.NewTimeZone("America/Chicago", strings.Repeat("a", 101))
	assert.ErrorIs(t, err, time.ErrInvalidTimeZone)
}

func Test_TimeZone_At(t *testing.T) {
	zone := time.MustParseTimeZone("America/Chicago")

	offset, err := zone.OffsetAt(time.MustParseDateTime("2026-01-15T12:00:00Z"))
	assert.NoError(t, err)
	assert.Equal(t, "-06:00", offset)

	abbreviation, err := zone.AbbreviationAt(time.MustParseDateTime("2026-01-15T12:00:00Z"))
	assert.NoError(t, err)
	assert.Equal(t, "CST", abbreviation)

	offset, err = zone.OffsetAt(time.MustParseDateTime("2026-07-15T12:00:00Z"))
	assert.NoError(t, err)
	assert.Equal(t, "-05:00", offset)

	utcOffset, err := time.MustParseTimeZone("UTC").OffsetAt(time.MustParseDateTime("2026-07-15T12:00:00Z"))
	assert.NoError(t, err)
	assert.Equal(t, "Z", utcOffset)
}

func Test_TimeZone_JSON(t *testing.T) {
	original := time.MustParseTimeZone("America/Chicago")

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Equal(t, `"America/Chicago"`, string(data))

	var decoded time.TimeZone
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original.Identifier, decoded.Identifier)

	assert.ErrorIs(t, json.Unmarshal([]byte(`"Not/AZone"`), &decoded), time.ErrInvalidTimeZone)
}

func Test_TimeZones_Data(t *testing.T) {
	assert.NotEmpty(t, time.TimeZones)

	seen := map[string]bool{}

	for _, zone := range time.TimeZones {
		assert.NoError(t, zone.Validate(), zone.Identifier)

		assert.False(t, seen[zone.Identifier], zone.Identifier)
		seen[zone.Identifier] = true
	}

	zone, ok := time.GetTimeZone("America/Chicago")
	assert.True(t, ok)
	assert.Equal(t, "America/Chicago", zone.Identifier)
}
