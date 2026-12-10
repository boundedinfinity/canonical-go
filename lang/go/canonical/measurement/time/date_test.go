package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/stretchr/testify/assert"
)

func Test_Date_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"plain", "1990-07-14", true},
		{"leap day", "2024-02-29", true},
		{"one-digit month", "1990-7-14", false},
		{"day does not exist", "2026-02-30", false},
		{"wrong format", "14/07/1990", false},
		{"empty", "", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			d, err := time.ParseDate(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, d.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidDate)
			}
		})
	}
}

func Test_Date_Validate(t *testing.T) {
	assert.ErrorIs(t, time.ZeroDate.Validate(), time.ErrInvalidDate)
	assert.NoError(t, time.MustParseDate("1990-07-14").Validate())
}

func Test_Date_Today(t *testing.T) {
	for _, offset := range []string{"Z", "z", "-05:00", "+09:30"} {
		d, err := time.Today(offset)
		assert.NoError(t, err)
		assert.False(t, d.IsZero())
	}

	_, err := time.Today("bogus")
	assert.ErrorIs(t, err, time.ErrInvalidDate)
}

func Test_Date_JSON(t *testing.T) {
	original := time.MustParseDate("1990-07-14")

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Equal(t, `"1990-07-14"`, string(data))

	var decoded time.Date
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original, decoded)

	var untouched = original
	assert.NoError(t, json.Unmarshal([]byte("null"), &untouched))
	assert.Equal(t, original, untouched)
	assert.ErrorIs(t, json.Unmarshal([]byte(`"1990-7-14"`), &decoded), time.ErrInvalidDate)
}

func Test_DateRange_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"closed", "2026-01-01/2026-12-31", true},
		{"open end", "2026-01-01/..", true},
		{"open start", "../2026-12-31", true},
		{"both open", "../..", false},
		{"reversed", "2026-12-31/2026-01-01", false},
		{"one date", "2026-01-01", false},
		{"three parts", "2026-01-01/2026-02-01/2026-03-01", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			r, err := time.ParseDateRange(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, r.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidDateRange)
			}
		})
	}
}

func Test_DateRange_Operations(t *testing.T) {
	r := time.MustParseDateRange("2026-01-01/2026-01-31")

	days, err := r.Days()
	assert.NoError(t, err)
	assert.Equal(t, 31, days)

	assert.True(t, r.Contains(time.MustParseDate("2026-01-01")))
	assert.True(t, r.Contains(time.MustParseDate("2026-01-31")))
	assert.False(t, r.Contains(time.MustParseDate("2026-02-01")))
	assert.True(t, r.Before(time.MustParseDate("2025-12-31")))
	assert.False(t, r.Before(time.MustParseDate("2026-01-01")))
	assert.True(t, r.After(time.MustParseDate("2026-02-01")))

	openEnd := time.MustParseDateRange("2026-01-01/..")
	assert.True(t, openEnd.Contains(time.MustParseDate("9999-12-31")))
	assert.False(t, openEnd.After(time.MustParseDate("9999-12-31")))
	_, err = openEnd.Days()
	assert.ErrorIs(t, err, time.ErrInvalidDateRange)

	assert.True(t, r.Overlaps(time.MustParseDateRange("2026-01-31/2026-02-05")))
	assert.True(t, r.Overlaps(time.MustParseDateRange("../2026-01-01")))
	assert.False(t, r.Overlaps(time.MustParseDateRange("2026-02-01/2026-03-01")))
}

func Test_DateRange_JSON(t *testing.T) {
	original := time.MustParseDateRange("2026-01-01/..")

	data, err := json.Marshal(original)
	assert.NoError(t, err)
	assert.Equal(t, `"2026-01-01/.."`, string(data))

	var decoded time.DateRange
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original.String(), decoded.String())
	assert.ErrorIs(t, json.Unmarshal([]byte(`"../.."`), &decoded), time.ErrInvalidDateRange)
	assert.True(t, errorer.Is(json.Unmarshal([]byte(`"nope"`), &decoded), time.ErrInvalidDateRange))
}
