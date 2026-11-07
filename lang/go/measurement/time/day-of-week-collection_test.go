package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_DayOfWeekCollection_AddDay(t *testing.T) {
	r := time.DayOfWeekCollection{Id: testId}

	assert.NoError(t, r.AddDay(time.Saturday))
	assert.NoError(t, r.AddDay(time.Monday))
	assert.NoError(t, r.AddDay(time.Wednesday))
	assert.NoError(t, r.AddDay(time.Monday), "adding a present day does nothing")
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Wednesday, time.Saturday}, r.Days, "ISO order, no repeats")

	assert.ErrorIs(t, r.AddDay(time.ZeroDayOfWeek), time.ErrInvalidDayOfWeek)
	assert.ErrorIs(t, r.AddDay(time.DayOfWeek(8)), time.ErrInvalidDayOfWeek)
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Wednesday, time.Saturday}, r.Days, "invalid days are not added")
}

func Test_DayOfWeekCollection_AddRange(t *testing.T) {
	tcs := []struct {
		name       string
		start, end time.DayOfWeek
		expected   []time.DayOfWeek
	}{
		{
			name:     "weekdays",
			start:    time.Monday,
			end:      time.Friday,
			expected: []time.DayOfWeek{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday},
		},
		{
			name:     "single day",
			start:    time.Saturday,
			end:      time.Saturday,
			expected: []time.DayOfWeek{time.Saturday},
		},
		{
			name:     "whole week",
			start:    time.Monday,
			end:      time.Sunday,
			expected: time.DaysOfWeek,
		},
		{
			name:     "wraps past sunday",
			start:    time.Friday,
			end:      time.Monday,
			expected: []time.DayOfWeek{time.Monday, time.Friday, time.Saturday, time.Sunday},
		},
		{
			name:     "wraps to the whole week",
			start:    time.Tuesday,
			end:      time.Monday,
			expected: time.DaysOfWeek,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			r := time.DayOfWeekCollection{Id: testId}

			assert.NoError(tt, r.AddRange(tc.start, tc.end))
			assert.Equal(tt, tc.expected, r.Days)
			assert.NoError(tt, r.Validate())
		})
	}
}

func Test_DayOfWeekCollection_AddRange_Invalid(t *testing.T) {
	r := time.MustNewDayOfWeekCollection(time.Sunday)

	assert.ErrorIs(t, r.AddRange(time.ZeroDayOfWeek, time.Friday), time.ErrInvalidDayOfWeek)
	assert.ErrorIs(t, r.AddRange(time.Monday, time.DayOfWeek(8)), time.ErrInvalidDayOfWeek)
	assert.Equal(t, []time.DayOfWeek{time.Sunday}, r.Days, "nothing is added")
}

func Test_DayOfWeekCollection_WorkingDays(t *testing.T) {
	r := time.DayOfWeekCollection{Id: testId}

	assert.NoError(t, r.AddRange(time.Monday, time.Friday))
	assert.NoError(t, r.AddDay(time.Saturday))
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday, time.Saturday}, r.Days)

	assert.NoError(t, r.AddRange(time.Wednesday, time.Saturday), "overlapping ranges store each day once")
	assert.Len(t, r.Days, 6)
}

func Test_DayOfWeekCollection_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.DayOfWeekCollection
		errs  []error
	}{
		{name: "empty", input: time.DayOfWeekCollection{Id: testId}},
		{name: "valid", input: time.DayOfWeekCollection{Id: testId, Days: []time.DayOfWeek{time.Monday, time.Saturday}}},
		{
			name:  "invalid day",
			input: time.DayOfWeekCollection{Id: testId, Days: []time.DayOfWeek{time.Monday, time.ZeroDayOfWeek}},
			errs:  []error{time.ErrInvalidDayOfWeekCollection, time.ErrDays, time.ErrInvalidDayOfWeek},
		},
		{
			name:  "duplicate day",
			input: time.DayOfWeekCollection{Id: testId, Days: []time.DayOfWeek{time.Monday, time.Tuesday, time.Monday}},
			errs:  []error{time.ErrInvalidDayOfWeekCollection, time.ErrDays, time.ErrDuplicateDay},
		},
		{
			name:  "every failure is reported",
			input: time.DayOfWeekCollection{Id: testId, Days: []time.DayOfWeek{time.Friday, time.Friday, time.DayOfWeek(9)}},
			errs:  []error{time.ErrDuplicateDay, time.ErrInvalidDayOfWeek},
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

func Test_NewDayOfWeekCollection(t *testing.T) {
	actual, err := time.NewDayOfWeekCollection(time.Saturday, time.Monday, time.Saturday)
	assert.NoError(t, err)
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Saturday}, actual.Days)

	actual, err = time.NewDayOfWeekCollection()
	assert.NoError(t, err)
	assert.Empty(t, actual.Days)

	_, err = time.NewDayOfWeekCollection(time.Monday, time.ZeroDayOfWeek)
	assert.ErrorIs(t, err, time.ErrInvalidDayOfWeek)

	assert.Panics(t, func() { time.MustNewDayOfWeekCollection(time.DayOfWeek(8)) })
}

func Test_DayOfWeekCollection_JSON(t *testing.T) {
	expected := time.MustNewDayOfWeekCollection(time.Monday, time.Tuesday, time.Saturday)
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":["Monday","Tuesday","Saturday"]}`, string(data))

	actual := time.DayOfWeekCollection{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(time.DayOfWeekCollection{Id: testId})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":[]}`, string(data), "empty encodes as []")
}

func Test_DayOfWeekCollection_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewDayOfWeekCollection(time.Sunday)
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.DayOfWeekCollection
		expected []time.DayOfWeek
		err      error
	}{
		{name: "days", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":["mon","Fri"]}`, expected: []time.DayOfWeek{time.Monday, time.Friday}},
		{name: "empty", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":[]}`, expected: []time.DayOfWeek{}},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid.Days},
		{name: "duplicate leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":["Mon","Monday"]}`, start: valid, expected: valid.Days, err: time.ErrDuplicateDay},
		{name: "invalid day leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":["Funday"]}`, start: valid, expected: valid.Days, err: time.ErrInvalidDayOfWeek},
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

			assert.Equal(tt, tc.expected, actual.Days)
		})
	}
}

func Test_DayOfWeekCollection_BeforeAfter(t *testing.T) {
	c := time.MustNewDayOfWeekCollection(time.Tuesday, time.Thursday)

	tcs := []struct {
		name          string
		input         time.DayOfWeek
		before, after bool
	}{
		{name: "before earliest", input: time.Monday, before: true},
		{name: "earliest", input: time.Tuesday},
		{name: "in a gap", input: time.Wednesday},
		{name: "latest", input: time.Thursday},
		{name: "after latest", input: time.Sunday, after: true},
		{name: "invalid", input: time.ZeroDayOfWeek},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, c.Before(tc.input), "Before")
			assert.Equal(tt, tc.after, c.After(tc.input), "After")
		})
	}

	assert.False(t, time.DayOfWeekCollection{Id: testId}.Before(time.Monday), "empty")
	assert.False(t, time.DayOfWeekCollection{Id: testId}.After(time.Sunday), "empty")

	wrapped := time.DayOfWeekCollection{Id: testId}
	assert.NoError(t, wrapped.AddRange(time.Friday, time.Monday))
	assert.False(t, wrapped.Before(time.Monday), "does not wrap")
	assert.False(t, wrapped.After(time.Sunday), "does not wrap")
}
