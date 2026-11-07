package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func yq(s string) time.YearQuarter {
	return time.MustParseYearQuarter(s)
}

func Test_YearQuarterRange_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.YearQuarterRange
		errs  []error
	}{
		{name: "across years", input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q2"), End: yq("2028-Q1")}},
		{name: "within a year", input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q1"), End: yq("2026-Q4")}},
		{name: "single quarter", input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q2"), End: yq("2026-Q2")}},
		{name: "Q4 into next Q1", input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q4"), End: yq("2027-Q1")}},
		{
			name:  "missing start",
			input: time.YearQuarterRange{Id: testId, End: yq("2028-Q1")},
			errs:  []error{time.ErrInvalidYearQuarterRange, time.ErrStart, time.ErrInvalidYearQuarter},
		},
		{
			name:  "missing end",
			input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q2")},
			errs:  []error{time.ErrInvalidYearQuarterRange, time.ErrEnd, time.ErrInvalidYearQuarter, time.ErrOrder},
		},
		{
			name:  "start after end in the same year",
			input: time.YearQuarterRange{Id: testId, Start: yq("2026-Q3"), End: yq("2026-Q2")},
			errs:  []error{time.ErrInvalidYearQuarterRange, time.ErrOrder},
		},
		{
			name:  "start year after end year",
			input: time.YearQuarterRange{Id: testId, Start: yq("2028-Q1"), End: yq("2026-Q2")},
			errs:  []error{time.ErrInvalidYearQuarterRange, time.ErrOrder},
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

func Test_YearQuarterRange_Operations(t *testing.T) {
	r := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))

	tcs := []struct {
		input    string
		before   bool
		contains bool
		after    bool
	}{
		{input: "2025-Q4", before: true},
		{input: "2026-Q1", before: true},
		{input: "2026-Q2", contains: true},
		{input: "2026-Q4", contains: true},
		{input: "2027-Q1", contains: true},
		{input: "2027-Q4", contains: true},
		{input: "2028-Q1", contains: true},
		{input: "2028-Q2", after: true},
		{input: "2029-Q1", after: true},
	}

	for _, tc := range tcs {
		t.Run(tc.input, func(tt *testing.T) {
			q := yq(tc.input)

			assert.Equal(tt, tc.before, r.Before(q), "Before")
			assert.Equal(tt, tc.contains, r.Contains(q), "Contains")
			assert.Equal(tt, tc.after, r.After(q), "After")
		})
	}
}

func Test_YearQuarterRange_Overlaps(t *testing.T) {
	r := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))

	tcs := []struct {
		name       string
		start, end string
		expected   bool
	}{
		{name: "entirely before", start: "2025-Q1", end: "2026-Q1"},
		{name: "touches start", start: "2025-Q1", end: "2026-Q2", expected: true},
		{name: "inside", start: "2027-Q1", end: "2027-Q4", expected: true},
		{name: "contains", start: "2020-Q1", end: "2030-Q4", expected: true},
		{name: "touches end", start: "2028-Q1", end: "2029-Q4", expected: true},
		{name: "entirely after", start: "2028-Q2", end: "2029-Q4"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			other := time.MustNewYearQuarterRange(yq(tc.start), yq(tc.end))

			assert.Equal(tt, tc.expected, r.Overlaps(other))
			assert.Equal(tt, tc.expected, other.Overlaps(r), "symmetric")
		})
	}
}

func Test_NewYearQuarterRange(t *testing.T) {
	actual, err := time.NewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))
	assert.NoError(t, err)
	assert.Equal(t, yq("2026-Q2"), actual.Start)
	assert.Equal(t, yq("2028-Q1"), actual.End)

	_, err = time.NewYearQuarterRange(yq("2028-Q1"), yq("2026-Q2"))
	assert.ErrorIs(t, err, time.ErrOrder)

	assert.Panics(t, func() { time.MustNewYearQuarterRange(yq("2028-Q1"), yq("2026-Q2")) })
}

func Test_YearQuarterRange_JSON(t *testing.T) {
	expected := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"2026-Q2","end":"2028-Q1"}`, string(data))

	actual := time.YearQuarterRange{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)
}

func Test_YearQuarterRange_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.YearQuarterRange
		expected time.YearQuarterRange
		err      error
	}{
		{name: "valid", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"2026-Q2","end":"2028-Q1"}`, expected: valid},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid},
		{name: "start after end leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"2028-Q1","end":"2026-Q2"}`, start: valid, expected: valid, err: time.ErrOrder},
		{name: "missing start", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","end":"2028-Q1"}`, err: time.ErrStart},
		{name: "missing end", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"2026-Q2"}`, err: time.ErrEnd},
		{name: "invalid year quarter", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"2026-Q5","end":"2028-Q1"}`, err: time.ErrInvalidYearQuarter},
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

			assert.Equal(tt, tc.expected, actual)
		})
	}
}
