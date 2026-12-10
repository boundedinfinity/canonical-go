package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_DateTime_Parse(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
	}{
		{"utc", "2026-12-02T14:30:00Z", "2026-12-02T14:30:00Z"},
		{"offset and fraction", "2026-12-02 14:30:00.5-05:00", "2026-12-02T14:30:00.5-05:00"},
		{"lowercase", "2026-12-02t14:30:00z", "2026-12-02T14:30:00Z"},
		{"leap second read as 59", "2026-12-02T23:59:60Z", "2026-12-02T23:59:59Z"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			dt, err := time.ParseDateTime(tc.input)
			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, dt.String())
		})
	}
}

func Test_DateTime_Invalid(t *testing.T) {
	tcs := []struct {
		name  string
		input string
	}{
		{"no seconds", "2026-12-02T14:30Z"},
		{"no offset", "2026-12-02T14:30:00"},
		{"day does not exist", "2026-02-30T14:30:00Z"},
		{"hour out of range", "2026-12-02T24:30:00Z"},
		{"date only", "2026-12-02"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			_, err := time.ParseDateTime(tc.input)
			assert.ErrorIs(tt, err, time.ErrInvalidDateTime)
		})
	}
}

func Test_DateTime_Date(t *testing.T) {
	dt := time.MustParseDateTime("2026-12-02T23:30:00-05:00")
	assert.Equal(t, "2026-12-02", dt.Date().String())

	utc := time.MustParseDateTime("2026-12-02T23:30:00Z")
	assert.Equal(t, "2026-12-02", utc.Date().String())
}

func Test_DateTime_Add(t *testing.T) {
	tcs := []struct {
		name     string
		start    string
		duration string
		expected string
	}{
		{"month clamps to last day", "2026-01-31T00:00:00Z", "P1M", "2026-02-28T00:00:00Z"},
		{"years months days time", "2026-01-31T00:00:00Z", "P1Y2M10DT2H30M", "2027-04-10T02:30:00Z"},
		{"weeks", "2026-01-01T00:00:00Z", "P2W", "2026-01-15T00:00:00Z"},
		{"minutes", "2026-12-02T14:30:00-05:00", "PT90M", "2026-12-02T16:00:00-05:00"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			got, err := time.MustParseDateTime(tc.start).Add(time.MustParseDuration(tc.duration))
			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, got.String())
		})
	}

	_, err := time.MustParseDateTime("2026-01-01T00:00:00Z").Add(time.Duration("nope"))
	assert.ErrorIs(t, err, time.ErrInvalidDuration)
}

func Test_DateTime_Equal(t *testing.T) {
	assert.True(t, time.MustParseDateTime("2026-12-02T14:30:00Z").Equal(time.MustParseDateTime("2026-12-02T09:30:00-05:00")))
	assert.True(t, time.MustParseDateTime("2026-12-02T14:30:00Z").Equal(time.MustParseDateTime("2026-12-02t14:30:00z")))
	assert.False(t, time.MustParseDateTime("2026-12-02T14:30:00Z").Equal(time.MustParseDateTime("2026-12-02T14:30:01Z")))
}

func Test_DateTime_Now(t *testing.T) {
	assert.False(t, time.Now().IsZero())
	assert.ErrorIs(t, time.ZeroDateTime.Validate(), time.ErrInvalidDateTime)
}

func Test_DateTime_JSON(t *testing.T) {
	original := time.MustParseDateTime("2026-12-02T14:30:00-05:00")

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Equal(t, `"2026-12-02T14:30:00-05:00"`, string(data))

	var decoded time.DateTime
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.True(t, original.Equal(decoded))

	assert.ErrorIs(t, json.Unmarshal([]byte(`"2026-12-02T14:30Z"`), &decoded), time.ErrInvalidDateTime)
}

func Test_DateTimeRange(t *testing.T) {
	r := time.MustParseDateTimeRange("2026-12-02T14:30:00Z/2026-12-02T15:30:00Z")

	assert.True(t, r.Contains(time.MustParseDateTime("2026-12-02T15:30:00Z")))
	assert.True(t, r.Before(time.MustParseDateTime("2026-12-02T14:29:59Z")))
	assert.True(t, r.After(time.MustParseDateTime("2026-12-02T15:30:01Z")))

	assert.True(t, r.Overlaps(time.MustParseDateTimeRange("2026-12-02T15:30:00Z/2026-12-02T16:00:00Z")))
	assert.False(t, r.Overlaps(time.MustParseDateTimeRange("2026-12-02T15:30:01Z/2026-12-02T16:00:00Z")))

	single := time.MustParseDateTimeRange("2026-12-02T14:30:00Z/2026-12-02T14:30:00Z")
	assert.True(t, single.Contains(time.MustParseDateTime("2026-12-02T14:30:00Z")))

	_, err := time.ParseDateTimeRange("2026-12-02T15:30:00Z/2026-12-02T14:30:00Z")
	assert.ErrorIs(t, err, time.ErrInvalidDateTimeRange)

	// Ends with different offsets order as moments.
	assert.True(t, time.MustParseDateTimeRange("2026-12-02T22:00:00+02:00/2026-12-02T20:00:00Z").Start.Equal(time.MustParseDateTime("2026-12-02T20:00:00Z")))

	data, err := json.Marshal(r)
	assert.NoError(t, err)
	assert.Equal(t, `"2026-12-02T14:30:00Z/2026-12-02T15:30:00Z"`, string(data))
}
