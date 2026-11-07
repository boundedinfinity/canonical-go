package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

var (
	timeRangeStart = time.MustParseTime("09:00:00Z")
	timeRangeEnd   = time.MustParseTime("17:00:00Z")
)

func Test_TimeRange_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.TimeRange
		errs  []error
	}{
		{
			name:  "valid",
			input: time.TimeRange{Id: testId, Start: timeRangeStart, End: timeRangeEnd},
		},
		{
			name:  "start equals end",
			input: time.TimeRange{Id: testId, Start: timeRangeStart, End: timeRangeStart},
		},
		{
			name: "evening in a negative offset crosses midnight utc",
			input: time.TimeRange{
				Id:    testId,
				Start: time.MustParseTime("18:00:00-05:00"),
				End:   time.MustParseTime("20:00:00-05:00"),
			},
		},
		{
			name: "mixed offsets compare by instant",
			input: time.TimeRange{
				Id:    testId,
				Start: time.MustParseTime("09:00:00-05:00"),
				End:   time.MustParseTime("14:00:00Z"),
			},
		},
		{
			name:  "zero value is midnight to midnight",
			input: time.TimeRange{Id: testId},
		},
		{
			name:  "missing end reads as midnight",
			input: time.TimeRange{Id: testId, Start: timeRangeStart},
			errs:  []error{time.ErrInvalidTimeRange, time.ErrOrder},
		},
		{
			name:  "start after end",
			input: time.TimeRange{Id: testId, Start: timeRangeEnd, End: timeRangeStart},
			errs:  []error{time.ErrInvalidTimeRange, time.ErrOrder},
		},
		{
			name: "overnight does not wrap",
			input: time.TimeRange{
				Id:    testId,
				Start: time.MustParseTime("22:00:00Z"),
				End:   time.MustParseTime("02:00:00Z"),
			},
			errs: []error{time.ErrInvalidTimeRange, time.ErrOrder},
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

func Test_TimeRange_Operations(t *testing.T) {
	r := time.MustNewTimeRange(timeRangeStart, timeRangeEnd)

	tcs := []struct {
		name     string
		input    time.Time
		before   bool
		contains bool
		after    bool
	}{
		{name: "before start", input: time.MustParseTime("08:59:59Z"), before: true},
		{name: "at start", input: timeRangeStart, contains: true},
		{name: "inside", input: time.MustParseTime("12:00:00Z"), contains: true},
		{name: "at end", input: timeRangeEnd, contains: true},
		{name: "after end", input: time.MustParseTime("17:00:00.001Z"), after: true},
		{name: "start in another offset", input: time.MustParseTime("04:00:00-05:00"), contains: true},
		{name: "before start in another offset", input: time.MustParseTime("03:59:59-05:00"), before: true},
		{name: "midnight", input: time.ZeroTime, before: true},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, r.Before(tc.input), "Before")
			assert.Equal(tt, tc.contains, r.Contains(tc.input), "Contains")
			assert.Equal(tt, tc.after, r.After(tc.input), "After")
		})
	}
}

func Test_TimeRange_Operations_NegativeOffset(t *testing.T) {
	r := time.MustNewTimeRange(time.MustParseTime("18:00:00-05:00"), time.MustParseTime("20:00:00-05:00"))

	assert.True(t, r.Before(time.MustParseTime("17:59:59-05:00")))
	assert.True(t, r.Contains(time.MustParseTime("19:00:00-05:00")))
	assert.True(t, r.After(time.MustParseTime("20:00:01-05:00")))
}

func Test_TimeRange_Overlaps(t *testing.T) {
	r := time.MustNewTimeRange(timeRangeStart, timeRangeEnd)
	at := time.MustParseTime

	tcs := []struct {
		name     string
		input    time.TimeRange
		expected bool
	}{
		{name: "entirely before", input: time.MustNewTimeRange(at("06:00:00Z"), at("08:59:59Z"))},
		{name: "touches start", input: time.MustNewTimeRange(at("06:00:00Z"), timeRangeStart), expected: true},
		{name: "overlaps start", input: time.MustNewTimeRange(at("06:00:00Z"), at("10:00:00Z")), expected: true},
		{name: "inside", input: time.MustNewTimeRange(at("10:00:00Z"), at("11:00:00Z")), expected: true},
		{name: "same range", input: r, expected: true},
		{name: "contains", input: time.MustNewTimeRange(at("06:00:00Z"), at("20:00:00Z")), expected: true},
		{name: "overlaps end", input: time.MustNewTimeRange(at("16:00:00Z"), at("20:00:00Z")), expected: true},
		{name: "touches end", input: time.MustNewTimeRange(timeRangeEnd, at("20:00:00Z")), expected: true},
		{name: "entirely after", input: time.MustNewTimeRange(at("17:00:01Z"), at("20:00:00Z"))},
		{name: "single instant inside", input: time.MustNewTimeRange(at("12:00:00Z"), at("12:00:00Z")), expected: true},
		{name: "touches end in another offset", input: time.MustNewTimeRange(at("12:00:00-05:00"), at("15:00:00-05:00")), expected: true},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.expected, r.Overlaps(tc.input))
			assert.Equal(tt, tc.expected, tc.input.Overlaps(r), "symmetric")
		})
	}
}

func Test_TimeRange_SingleInstant(t *testing.T) {
	r := time.MustNewTimeRange(timeRangeStart, timeRangeStart)

	assert.True(t, r.Contains(timeRangeStart))
	assert.True(t, r.After(timeRangeEnd))
	assert.True(t, r.Before(time.MustParseTime("08:00:00Z")))
}

func Test_NewTimeRange(t *testing.T) {
	actual, err := time.NewTimeRange(timeRangeStart, timeRangeEnd)
	assert.NoError(t, err)
	assert.Equal(t, timeRangeStart, actual.Start)
	assert.Equal(t, timeRangeEnd, actual.End)

	_, err = time.NewTimeRange(timeRangeEnd, timeRangeStart)
	assert.ErrorIs(t, err, time.ErrOrder)

	assert.Panics(t, func() { time.MustNewTimeRange(timeRangeEnd, timeRangeStart) })
}

func Test_TimeRange_JSON(t *testing.T) {
	expected := time.MustNewTimeRange(timeRangeStart, timeRangeEnd)
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"09:00:00Z","end":"17:00:00Z"}`, string(data))

	actual := time.TimeRange{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.True(t, expected.Start.Equal(actual.Start))
	assert.True(t, expected.End.Equal(actual.End))
}

func Test_TimeRange_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewTimeRange(timeRangeStart, timeRangeEnd)
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.TimeRange
		expected time.TimeRange
		err      error
	}{
		{
			name:     "valid",
			input:    `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"09:00:00Z","end":"17:00:00Z"}`,
			expected: valid,
		},
		{
			name:     "null leaves value unchanged",
			input:    `null`,
			start:    valid,
			expected: valid,
		},
		{
			name:     "start after end leaves value unchanged",
			input:    `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"17:00:00Z","end":"09:00:00Z"}`,
			start:    valid,
			expected: valid,
			err:      time.ErrOrder,
		},
		{
			name:  "missing end reads as midnight",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"09:00:00Z"}`,
			err:   time.ErrOrder,
		},
		{
			name:  "invalid time",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","start":"nope","end":"17:00:00Z"}`,
			err:   time.ErrInvalidTime,
		},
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

			assert.True(tt, tc.expected.Start.Equal(actual.Start))
			assert.True(tt, tc.expected.End.Equal(actual.End))
		})
	}
}
