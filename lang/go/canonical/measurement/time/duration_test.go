package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_PartialTime(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"plain", "14:30:00", true},
		{"fraction", "08:15:00.250", true},
		{"no seconds", "14:30", false},
		{"has offset", "14:30:00Z", false},
		{"hour out of range", "24:00:00", false},
		{"empty", "", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			p, err := time.ParsePartialTime(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, p.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidPartialTime)
			}
		})
	}

	data, err := json.Marshal(time.MustParsePartialTime("08:15:00.250"))
	assert.NoError(t, err)
	assert.Equal(t, `"08:15:00.250"`, string(data))
}

func Test_Duration(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"full", "P1Y2M10DT2H30M", true},
		{"minutes only", "PT90M", true},
		{"weeks", "P3W", true},
		{"time only", "PT1H30M", true},
		{"empty", "P", false},
		{"empty time part", "PT", false},
		{"weeks mixed with days", "P1W2D", false},
		{"skips months", "P1Y2D", false},
		{"fraction", "PT1.5H", false},
		{"lowercase", "p1d", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			d, err := time.ParseDuration(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, d.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidDuration)
			}
		})
	}

	data, err := json.Marshal(time.MustParseDuration("P3W"))
	assert.NoError(t, err)
	assert.Equal(t, `"P3W"`, string(data))

	var decoded time.Duration
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, "P3W", decoded.String())
}
