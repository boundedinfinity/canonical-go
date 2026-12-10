package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_Time_Parse(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
		valid    bool
	}{
		{"offset", "14:30:00-05:00", "14:30:00-05:00", true},
		{"utc", "14:30:00Z", "14:30:00Z", true},
		{"lowercase z", "14:30:00z", "14:30:00Z", true},
		{"fraction", "14:30:00.250+01:00", "14:30:00.25+01:00", true},
		{"leap second read as 59", "23:59:60Z", "23:59:59Z", true},
		{"no offset", "14:30:00", "", false},
		{"hour out of range", "24:00:00Z", "", false},
		{"no colon in offset", "14:30:00+0500", "", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			got, err := time.ParseTime(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.expected, got.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidTime)
			}
		})
	}
}

func Test_Time_PartialTime(t *testing.T) {
	assert.Equal(t, "14:30:00", time.MustParseTime("14:30:00-05:00").PartialTime().String())
	assert.Equal(t, "14:30:00.5", time.MustParseTime("14:30:00.5Z").PartialTime().String())
}

func Test_Time_JSON(t *testing.T) {
	original := time.MustParseTime("09:30:00-05:00")

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Equal(t, `"09:30:00-05:00"`, string(data))

	var decoded time.Time
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original.String(), decoded.String())

	assert.ErrorIs(t, json.Unmarshal([]byte(`"09:30"`), &decoded), time.ErrInvalidTime)
}

func Test_TimeRange(t *testing.T) {
	r := time.MustParseTimeRange("09:00:00-05:00/17:00:00-05:00")

	assert.True(t, r.Contains(time.MustParseTime("09:00:00-05:00")))
	assert.True(t, r.Contains(time.MustParseTime("17:00:00-05:00")))
	assert.False(t, r.Contains(time.MustParseTime("17:00:01-05:00")))
	assert.True(t, r.Before(time.MustParseTime("08:59:59-05:00")))
	assert.True(t, r.After(time.MustParseTime("17:00:01-05:00")))

	assert.True(t, r.Overlaps(time.MustParseTimeRange("17:00:00-05:00/18:00:00-05:00")))
	assert.False(t, r.Overlaps(time.MustParseTimeRange("18:00:00-05:00/19:00:00-05:00")))

	_, err := time.ParseTimeRange("17:00:00-05:00/09:00:00-05:00")
	assert.ErrorIs(t, err, time.ErrInvalidTimeRange)

	data, err := json.Marshal(r)
	assert.NoError(t, err)
	assert.Equal(t, `"09:00:00-05:00/17:00:00-05:00"`, string(data))
}
