package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_Year_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"plain", "2026", true},
		{"year zero", "0", true},
		{"negative", "-2999", true},
		{"leading zero", "02026", false},
		{"leading zero zero", "00", false},
		{"plus", "+2026", false},
		{"empty", "", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			y, err := time.ParseYear(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, y.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidYear)
			}
		})
	}
}

func Test_Year_IsLeap(t *testing.T) {
	assert.True(t, time.NewYear(2024).IsLeap())
	assert.False(t, time.NewYear(2026).IsLeap())
	assert.False(t, time.NewYear(1900).IsLeap())
	assert.True(t, time.NewYear(2000).IsLeap())
	assert.True(t, time.NewYear(0).IsLeap())
}

func Test_Year_JSON(t *testing.T) {
	data, err := json.Marshal(time.NewYear(-1200))
	assert.NoError(t, err)
	assert.Equal(t, `-1200`, string(data))

	var decoded time.Year
	assert.NoError(t, json.Unmarshal([]byte(`2026`), &decoded))
	assert.Equal(t, 2026, decoded.Number())

	assert.ErrorIs(t, json.Unmarshal([]byte(`"2026"`), &decoded), time.ErrInvalidYear)
}

func Test_YearRange(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"closed", "2026/2028", true},
		{"open end", "2026/..", true},
		{"open start", "../2026", true},
		{"both open", "../..", false},
		{"reversed", "2028/2026", false},
		{"bad year", "2026/26", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			r, err := time.ParseYearRange(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input, r.String())
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidYearRange)
			}
		})
	}

	r := time.MustParseYearRange("2026/2028")
	assert.True(t, r.Contains(time.NewYear(2026)))
	assert.True(t, r.Contains(time.NewYear(2028)))
	assert.False(t, r.Contains(time.NewYear(2029)))
	assert.True(t, r.Before(time.NewYear(2025)))
	assert.True(t, r.After(time.NewYear(2029)))

	openEnd := time.MustParseYearRange("2026/..")
	assert.True(t, openEnd.Contains(time.NewYear(99999)))
	assert.False(t, openEnd.After(time.NewYear(99999)))
	assert.True(t, openEnd.Before(time.NewYear(2025)))
	assert.False(t, openEnd.Before(time.NewYear(2027)))

	assert.True(t, openEnd.Overlaps(time.MustParseYearRange("2026/2026")))
	assert.True(t, openEnd.Overlaps(time.MustParseYearRange("2026/..")))
	assert.False(t, r.Overlaps(time.MustParseYearRange("2010/2020")))

	data, err := json.Marshal(r)
	assert.NoError(t, err)
	assert.Equal(t, `"2026/2028"`, string(data))
}

func Test_YearQuarter(t *testing.T) {
	yq := time.MustParseYearQuarter("2026-q2")
	assert.Equal(t, "2026-Q2", yq.String())
	assert.Equal(t, 0, yq.Compare(time.MustParseYearQuarter("2026-Q2")))
	assert.Equal(t, -1, yq.Compare(time.MustParseYearQuarter("2026-Q3")))
	assert.Equal(t, 1, yq.Compare(time.MustParseYearQuarter("2025-Q4")))

	for _, input := range []string{"2026Q2", "2026 Q2", "Q2-2026", "2026-Q5"} {
		_, err := time.ParseYearQuarter(input)
		assert.ErrorIs(t, err, time.ErrInvalidYearQuarter, input)
	}

	assert.ErrorIs(t, time.YearQuarter{Year: time.NewYear(2026)}.Validate(), time.ErrInvalidYearQuarter)

	data, err := json.Marshal(yq)
	assert.NoError(t, err)
	assert.Equal(t, `"2026-Q2"`, string(data))
}

func Test_YearQuarterRange(t *testing.T) {
	r := time.MustParseYearQuarterRange("2026-Q2/2028-Q1")

	assert.True(t, r.Contains(time.MustParseYearQuarter("2027-Q1")))
	assert.True(t, r.Contains(time.MustParseYearQuarter("2026-Q2")))
	assert.False(t, r.Contains(time.MustParseYearQuarter("2026-Q1")))
	assert.False(t, r.Contains(time.MustParseYearQuarter("2028-Q2")))
	assert.True(t, r.Before(time.MustParseYearQuarter("2026-Q1")))
	assert.True(t, r.After(time.MustParseYearQuarter("2028-Q2")))

	assert.True(t, r.Overlaps(time.MustParseYearQuarterRange("2028-Q1/2028-Q2")))
	assert.False(t, r.Overlaps(time.MustParseYearQuarterRange("2028-Q2/2028-Q3")))

	_, err := time.ParseYearQuarterRange("2028-Q1/2026-Q2")
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterRange)

	data, err := json.Marshal(r)
	assert.NoError(t, err)
	assert.Equal(t, `"2026-Q2/2028-Q1"`, string(data))
}
