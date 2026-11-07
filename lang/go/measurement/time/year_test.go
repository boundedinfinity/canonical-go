package time_test

import (
	"encoding/json"
	"testing"
	gotime "time"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_ParseYear(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected time.Year
		err      error
	}{
		{name: "modern", input: "2026", expected: 2026},
		{name: "year 0", input: "0", expected: 0},
		{name: "negative", input: "-1200", expected: -1200},
		{name: "deep past", input: "-2500000", expected: -2500000},
		{name: "leading zero", input: "0500", expected: 500},
		{name: "empty", input: "", err: time.ErrInvalidYear},
		{name: "minus only", input: "-", err: time.ErrInvalidYear},
		{name: "plus sign", input: "+2026", err: time.ErrInvalidYear},
		{name: "era suffix", input: "1200 BC", err: time.ErrInvalidYear},
		{name: "surrounding space", input: " 2026", err: time.ErrInvalidYear},
		{name: "fraction", input: "2026.5", err: time.ErrInvalidYear},
		{name: "overflow", input: "99999999999999999999", err: time.ErrInvalidYear},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := time.ParseYear(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_Year_IsLeap(t *testing.T) {
	tcs := []struct {
		year     time.Year
		expected bool
	}{
		{year: 2024, expected: true},
		{year: 2026},
		{year: 2000, expected: true},
		{year: 1900},
		{year: 0, expected: true},
		{year: -4, expected: true},
		{year: -1},
		{year: -100},
		{year: -400, expected: true},
	}

	for _, tc := range tcs {
		t.Run(tc.year.String(), func(tt *testing.T) {
			assert.Equal(tt, tc.expected, tc.year.IsLeap())
		})
	}
}

func Test_Year_Values(t *testing.T) {
	assert.Equal(t, 2026, time.Year(2026).Number())
	assert.Equal(t, "-1200", time.Year(-1200).String())
	assert.True(t, time.ZeroYear.IsZero())
	assert.NoError(t, time.ZeroYear.Validate(), "year 0 is valid")
}

func Test_NewYear(t *testing.T) {
	assert.Equal(t, time.Year(2026), time.NewYear(gotime.Date(2026, 11, 7, 12, 0, 0, 0, gotime.UTC)))

	// 23:30 on Dec 31 in UTC-5 is already the next year in UTC; the year in
	// t's own location is kept.
	loc := gotime.FixedZone("", -5*60*60)
	assert.Equal(t, time.Year(2026), time.NewYear(gotime.Date(2026, 12, 31, 23, 30, 0, 0, loc)))
}

func Test_Year_JSON(t *testing.T) {
	type wrapper struct {
		In time.Year `json:"in"`
	}

	expected := wrapper{In: -1200}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"in":-1200}`, string(data))

	var actual wrapper
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"in":"2026"}`), &actual), time.ErrInvalidYear)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"in":2026.5}`), &actual), time.ErrInvalidYear)
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`{"in":null}`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")
}

func Test_Year_Text(t *testing.T) {
	m := map[time.Year]string{-1200: "a", 2026: "b"}

	data, err := json.Marshal(m)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"-1200":"a","2026":"b"}`, string(data))

	var actual map[time.Year]string
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, m, actual)
}
