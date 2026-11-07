package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_YearCollection_AddYear(t *testing.T) {
	var c time.YearCollection

	assert.NoError(t, c.AddYear(2025))
	assert.NoError(t, c.AddYear(-500))
	assert.NoError(t, c.AddYear(0))
	assert.NoError(t, c.AddYear(2025), "adding a present year does nothing")
	assert.Equal(t, []time.Year{-500, 0, 2025}, c.Years, "in order, no repeats")
}

func Test_YearCollection_AddRange(t *testing.T) {
	tcs := []struct {
		name       string
		start, end time.Year
		expected   []time.Year
	}{
		{name: "span", start: 2022, end: 2025, expected: []time.Year{2022, 2023, 2024, 2025}},
		{name: "single year", start: 2019, end: 2019, expected: []time.Year{2019}},
		{name: "across year 0", start: -1, end: 1, expected: []time.Year{-1, 0, 1}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			var c time.YearCollection

			assert.NoError(tt, c.AddRange(tc.start, tc.end))
			assert.Equal(tt, tc.expected, c.Years)
			assert.NoError(tt, c.Validate())
		})
	}
}

func Test_YearCollection_AddRange_StartAfterEnd(t *testing.T) {
	c := time.MustNewYearCollection(2000)

	err := c.AddRange(2025, 2022)
	assert.ErrorIs(t, err, time.ErrInvalidYearCollection)
	assert.ErrorIs(t, err, time.ErrOrder)
	assert.Equal(t, []time.Year{2000}, c.Years, "nothing is added; years do not wrap")
}

func Test_YearCollection_Festival(t *testing.T) {
	var c time.YearCollection

	assert.NoError(t, c.AddYear(2019))
	assert.NoError(t, c.AddRange(2022, 2025))
	assert.Equal(t, []time.Year{2019, 2022, 2023, 2024, 2025}, c.Years)

	assert.NoError(t, c.AddRange(2024, 2026), "overlapping ranges store each year once")
	assert.Len(t, c.Years, 6)
}

func Test_YearCollection_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.YearCollection
		errs  []error
	}{
		{name: "empty", input: time.YearCollection{}},
		{name: "valid", input: time.YearCollection{Years: []time.Year{-2500000, 0, 2026}}},
		{
			name:  "duplicate year",
			input: time.YearCollection{Years: []time.Year{2019, 2020, 2019}},
			errs:  []error{time.ErrInvalidYearCollection, time.ErrYears, time.ErrDuplicateYear},
		},
		{
			name:  "duplicate year 0",
			input: time.YearCollection{Years: []time.Year{0, 0}},
			errs:  []error{time.ErrDuplicateYear},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_NewYearCollection(t *testing.T) {
	actual, err := time.NewYearCollection(2025, 2019, 2025)
	assert.NoError(t, err)
	assert.Equal(t, []time.Year{2019, 2025}, actual.Years)

	actual, err = time.NewYearCollection()
	assert.NoError(t, err)
	assert.Empty(t, actual.Years)

	assert.NotPanics(t, func() { time.MustNewYearCollection(0, -1) })
}

func Test_YearCollection_JSON(t *testing.T) {
	expected := time.MustNewYearCollection(-1200, 0, 2026)

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"years":[-1200,0,2026]}`, string(data))

	var actual time.YearCollection
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(time.YearCollection{})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"years":[]}`, string(data), "empty encodes as []")
}

func Test_YearCollection_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewYearCollection(2000)

	tcs := []struct {
		name     string
		input    string
		start    time.YearCollection
		expected []time.Year
		err      error
	}{
		{name: "years", input: `{"years":[2025,2019]}`, expected: []time.Year{2025, 2019}},
		{name: "empty", input: `{"years":[]}`, expected: []time.Year{}},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid.Years},
		{name: "duplicate leaves value unchanged", input: `{"years":[2019,2019]}`, start: valid, expected: valid.Years, err: time.ErrDuplicateYear},
		{name: "string year leaves value unchanged", input: `{"years":["2019"]}`, start: valid, expected: valid.Years, err: time.ErrInvalidYear},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.start
			err := actual.UnmarshalJSON([]byte(tc.input))

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			} else {
				assert.NoError(tt, err)
			}

			assert.Equal(tt, tc.expected, actual.Years)
		})
	}
}

func Test_YearCollection_BeforeAfter(t *testing.T) {
	c := time.MustNewYearCollection(2019, 2025)

	tcs := []struct {
		name          string
		input         time.Year
		before, after bool
	}{
		{name: "far past", input: -500, before: true},
		{name: "before earliest", input: 2018, before: true},
		{name: "earliest", input: 2019},
		{name: "in a gap", input: 2022},
		{name: "latest", input: 2025},
		{name: "after latest", input: 2026, after: true},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, c.Before(tc.input), "Before")
			assert.Equal(tt, tc.after, c.After(tc.input), "After")
		})
	}

	assert.False(t, time.YearCollection{}.Before(0), "empty")
	assert.False(t, time.YearCollection{}.After(0), "empty")

	unsorted := time.YearCollection{Years: []time.Year{2025, 2019}}
	assert.True(t, unsorted.Before(2018), "uses the earliest year even when decoded out of order")
	assert.True(t, unsorted.After(2026), "uses the latest year even when decoded out of order")
}
