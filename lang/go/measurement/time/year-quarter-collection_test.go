package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func yqs(ss ...string) []time.YearQuarter {
	out := make([]time.YearQuarter, len(ss))

	for i, s := range ss {
		out[i] = yq(s)
	}

	return out
}

func Test_YearQuarterCollection_AddYearQuarter(t *testing.T) {
	c := time.YearQuarterCollection{Id: testId}

	assert.NoError(t, c.AddYearQuarter(yq("2026-Q2")))
	assert.NoError(t, c.AddYearQuarter(yq("2025-Q4")))
	assert.NoError(t, c.AddYearQuarter(yq("2026-Q1")))
	assert.NoError(t, c.AddYearQuarter(yq("2026-Q2")), "adding a present year quarter does nothing")
	assert.Equal(t, yqs("2025-Q4", "2026-Q1", "2026-Q2"), c.YearQuarters, "in order, no repeats")

	assert.ErrorIs(t, c.AddYearQuarter(time.ZeroYearQuarter), time.ErrInvalidYearQuarter)
	assert.ErrorIs(t, c.AddYearQuarter(time.YearQuarter{Year: 2026, Quarter: 5}), time.ErrInvalidYearQuarter)
	assert.Len(t, c.YearQuarters, 3, "invalid year quarters are not added")
}

func Test_YearQuarterCollection_AddRange(t *testing.T) {
	tcs := []struct {
		name       string
		start, end string
		expected   []time.YearQuarter
	}{
		{name: "within a year", start: "2026-Q1", end: "2026-Q3", expected: yqs("2026-Q1", "2026-Q2", "2026-Q3")},
		{name: "single quarter", start: "2026-Q2", end: "2026-Q2", expected: yqs("2026-Q2")},
		{name: "Q4 rolls into next year", start: "2026-Q3", end: "2027-Q1", expected: yqs("2026-Q3", "2026-Q4", "2027-Q1")},
		{name: "across year 0", start: "-1-Q4", end: "0-Q1", expected: yqs("-1-Q4", "0-Q1")},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			c := time.YearQuarterCollection{Id: testId}

			assert.NoError(tt, c.AddRange(yq(tc.start), yq(tc.end)))
			assert.Equal(tt, tc.expected, c.YearQuarters)
			assert.NoError(tt, c.Validate())
		})
	}
}

func Test_YearQuarterCollection_AddRange_MultipleYears(t *testing.T) {
	c := time.YearQuarterCollection{Id: testId}

	assert.NoError(t, c.AddRange(yq("2026-Q2"), yq("2028-Q1")))
	assert.Len(t, c.YearQuarters, 8)
	assert.Equal(t, yq("2026-Q2"), c.YearQuarters[0])
	assert.Equal(t, yq("2028-Q1"), c.YearQuarters[7])
}

func Test_YearQuarterCollection_AddRange_Invalid(t *testing.T) {
	c := time.MustNewYearQuarterCollection(yq("2020-Q1"))

	err := c.AddRange(yq("2027-Q1"), yq("2026-Q3"))
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterCollection)
	assert.ErrorIs(t, err, time.ErrOrder)

	assert.ErrorIs(t, c.AddRange(time.ZeroYearQuarter, yq("2026-Q3")), time.ErrInvalidYearQuarter)
	assert.ErrorIs(t, c.AddRange(yq("2026-Q1"), time.ZeroYearQuarter), time.ErrInvalidYearQuarter)
	assert.Equal(t, yqs("2020-Q1"), c.YearQuarters, "nothing is added")
}

func Test_YearQuarterCollection_Funding(t *testing.T) {
	c := time.YearQuarterCollection{Id: testId}

	assert.NoError(t, c.AddYearQuarter(yq("2025-Q4")))
	assert.NoError(t, c.AddRange(yq("2026-Q2"), yq("2027-Q1")))
	assert.Equal(t, yqs("2025-Q4", "2026-Q2", "2026-Q3", "2026-Q4", "2027-Q1"), c.YearQuarters)

	assert.NoError(t, c.AddRange(yq("2026-Q4"), yq("2027-Q2")), "overlapping ranges store each year quarter once")
	assert.Len(t, c.YearQuarters, 6)
}

func Test_YearQuarterCollection_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.YearQuarterCollection
		errs  []error
	}{
		{name: "empty", input: time.YearQuarterCollection{Id: testId}},
		{name: "valid", input: time.YearQuarterCollection{Id: testId, YearQuarters: yqs("2025-Q4", "2026-Q1")}},
		{
			name:  "invalid year quarter",
			input: time.YearQuarterCollection{Id: testId, YearQuarters: []time.YearQuarter{yq("2026-Q1"), time.ZeroYearQuarter}},
			errs:  []error{time.ErrInvalidYearQuarterCollection, time.ErrYearQuarters, time.ErrInvalidYearQuarter},
		},
		{
			name:  "duplicate year quarter",
			input: time.YearQuarterCollection{Id: testId, YearQuarters: yqs("2026-Q1", "2026-Q2", "2026-Q1")},
			errs:  []error{time.ErrInvalidYearQuarterCollection, time.ErrYearQuarters, time.ErrDuplicateYearQuarter},
		},
		{
			name:  "same quarter in different years is not a duplicate",
			input: time.YearQuarterCollection{Id: testId, YearQuarters: yqs("2026-Q1", "2027-Q1")},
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

func Test_NewYearQuarterCollection(t *testing.T) {
	actual, err := time.NewYearQuarterCollection(yq("2027-Q1"), yq("2026-Q2"), yq("2027-Q1"))
	assert.NoError(t, err)
	assert.Equal(t, yqs("2026-Q2", "2027-Q1"), actual.YearQuarters)

	actual, err = time.NewYearQuarterCollection()
	assert.NoError(t, err)
	assert.Empty(t, actual.YearQuarters)

	_, err = time.NewYearQuarterCollection(yq("2026-Q1"), time.ZeroYearQuarter)
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarter)

	assert.Panics(t, func() { time.MustNewYearQuarterCollection(time.ZeroYearQuarter) })
}

func Test_YearQuarterCollection_JSON(t *testing.T) {
	expected := time.MustNewYearQuarterCollection(yqs("2025-Q4", "2026-Q2")...)
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":["2025-Q4","2026-Q2"]}`, string(data))

	actual := time.YearQuarterCollection{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(time.YearQuarterCollection{Id: testId})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":[]}`, string(data), "empty encodes as []")
}

func Test_YearQuarterCollection_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewYearQuarterCollection(yq("2020-Q1"))
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.YearQuarterCollection
		expected []time.YearQuarter
		err      error
	}{
		{name: "year quarters", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":["2026-q2","2025-Q4"]}`, expected: yqs("2026-Q2", "2025-Q4")},
		{name: "empty", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":[]}`, expected: []time.YearQuarter{}},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid.YearQuarters},
		{name: "duplicate leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":["2026-Q1","2026-q1"]}`, start: valid, expected: valid.YearQuarters, err: time.ErrDuplicateYearQuarter},
		{name: "invalid year quarter leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","year-quarters":["2026Q1"]}`, start: valid, expected: valid.YearQuarters, err: time.ErrInvalidYearQuarter},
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

			assert.Equal(tt, tc.expected, actual.YearQuarters)
		})
	}
}

func Test_YearQuarterCollection_BeforeAfter(t *testing.T) {
	c := time.MustNewYearQuarterCollection(yqs("2026-Q2", "2027-Q1")...)

	tcs := []struct {
		name          string
		input         time.YearQuarter
		before, after bool
	}{
		{name: "earlier year", input: yq("2025-Q4"), before: true},
		{name: "earlier quarter", input: yq("2026-Q1"), before: true},
		{name: "earliest", input: yq("2026-Q2")},
		{name: "in a gap", input: yq("2026-Q3")},
		{name: "latest", input: yq("2027-Q1")},
		{name: "later quarter", input: yq("2027-Q2"), after: true},
		{name: "later year", input: yq("2028-Q1"), after: true},
		{name: "invalid", input: time.ZeroYearQuarter},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, c.Before(tc.input), "Before")
			assert.Equal(tt, tc.after, c.After(tc.input), "After")
		})
	}

	assert.False(t, time.YearQuarterCollection{Id: testId}.Before(yq("2026-Q1")), "empty")
	assert.False(t, time.YearQuarterCollection{Id: testId}.After(yq("2026-Q1")), "empty")

	unsorted := time.YearQuarterCollection{Id: testId, YearQuarters: yqs("2027-Q1", "2026-Q2")}
	assert.True(t, unsorted.Before(yq("2026-Q1")), "uses the earliest even when decoded out of order")
	assert.True(t, unsorted.After(yq("2027-Q2")), "uses the latest even when decoded out of order")
}
