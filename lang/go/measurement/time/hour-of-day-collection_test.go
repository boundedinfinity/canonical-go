package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_HourOfDayCollection_AddHour(t *testing.T) {
	c := time.HourOfDayCollection{Id: testId}

	assert.NoError(t, c.AddHour(17))
	assert.NoError(t, c.AddHour(9))
	assert.NoError(t, c.AddHour(0))
	assert.NoError(t, c.AddHour(9), "adding a present hour does nothing")
	assert.Equal(t, []time.HourOfDay{0, 9, 17}, c.Hours, "in order, no repeats")

	assert.ErrorIs(t, c.AddHour(24), time.ErrInvalidHourOfDay)
	assert.ErrorIs(t, c.AddHour(-1), time.ErrInvalidHourOfDay)
	assert.Equal(t, []time.HourOfDay{0, 9, 17}, c.Hours, "invalid hours are not added")
}

func Test_HourOfDayCollection_AddRange(t *testing.T) {
	tcs := []struct {
		name       string
		start, end time.HourOfDay
		expected   []time.HourOfDay
	}{
		{name: "morning", start: 9, end: 11, expected: []time.HourOfDay{9, 10, 11}},
		{name: "single hour", start: 12, end: 12, expected: []time.HourOfDay{12}},
		{name: "wraps past midnight", start: 22, end: 1, expected: []time.HourOfDay{0, 1, 22, 23}},
		{name: "ends at midnight", start: 23, end: 0, expected: []time.HourOfDay{0, 23}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			c := time.HourOfDayCollection{Id: testId}

			assert.NoError(tt, c.AddRange(tc.start, tc.end))
			assert.Equal(tt, tc.expected, c.Hours)
			assert.NoError(tt, c.Validate())
		})
	}
}

func Test_HourOfDayCollection_AddRange_WholeDay(t *testing.T) {
	c := time.HourOfDayCollection{Id: testId}
	assert.NoError(t, c.AddRange(0, 23))
	assert.Len(t, c.Hours, 24)

	wrapped := time.HourOfDayCollection{Id: testId}
	assert.NoError(t, wrapped.AddRange(1, 0), "wraps to the whole day")
	assert.Equal(t, c.Hours, wrapped.Hours)
}

func Test_HourOfDayCollection_AddRange_Invalid(t *testing.T) {
	c := time.MustNewHourOfDayCollection(12)

	assert.ErrorIs(t, c.AddRange(-1, 5), time.ErrInvalidHourOfDay)
	assert.ErrorIs(t, c.AddRange(9, 24), time.ErrInvalidHourOfDay)
	assert.Equal(t, []time.HourOfDay{12}, c.Hours, "nothing is added")
}

func Test_HourOfDayCollection_StaffedHours(t *testing.T) {
	c := time.HourOfDayCollection{Id: testId}

	assert.NoError(t, c.AddRange(9, 11))
	assert.NoError(t, c.AddRange(13, 16))
	assert.Equal(t, []time.HourOfDay{9, 10, 11, 13, 14, 15, 16}, c.Hours, "lunch hour 12 is left out")

	assert.NoError(t, c.AddRange(10, 14), "overlapping ranges store each hour once")
	assert.Len(t, c.Hours, 8)
}

func Test_HourOfDayCollection_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.HourOfDayCollection
		errs  []error
	}{
		{name: "empty", input: time.HourOfDayCollection{Id: testId}},
		{name: "valid", input: time.HourOfDayCollection{Id: testId, Hours: []time.HourOfDay{0, 23}}},
		{
			name:  "invalid hour",
			input: time.HourOfDayCollection{Id: testId, Hours: []time.HourOfDay{9, 24}},
			errs:  []error{time.ErrInvalidHourOfDayCollection, time.ErrHours, time.ErrInvalidHourOfDay},
		},
		{
			name:  "duplicate hour",
			input: time.HourOfDayCollection{Id: testId, Hours: []time.HourOfDay{9, 10, 9}},
			errs:  []error{time.ErrInvalidHourOfDayCollection, time.ErrHours, time.ErrDuplicateHour},
		},
		{
			name:  "duplicate midnight",
			input: time.HourOfDayCollection{Id: testId, Hours: []time.HourOfDay{0, 0}},
			errs:  []error{time.ErrDuplicateHour},
		},
		{
			name:  "every failure is reported",
			input: time.HourOfDayCollection{Id: testId, Hours: []time.HourOfDay{5, 5, -1}},
			errs:  []error{time.ErrDuplicateHour, time.ErrInvalidHourOfDay},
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

func Test_NewHourOfDayCollection(t *testing.T) {
	actual, err := time.NewHourOfDayCollection(17, 9, 17)
	assert.NoError(t, err)
	assert.Equal(t, []time.HourOfDay{9, 17}, actual.Hours)

	actual, err = time.NewHourOfDayCollection()
	assert.NoError(t, err)
	assert.Empty(t, actual.Hours)

	_, err = time.NewHourOfDayCollection(9, 24)
	assert.ErrorIs(t, err, time.ErrInvalidHourOfDay)

	assert.Panics(t, func() { time.MustNewHourOfDayCollection(-1) })
}

func Test_HourOfDayCollection_JSON(t *testing.T) {
	expected := time.MustNewHourOfDayCollection(0, 9, 23)
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[0,9,23]}`, string(data))

	actual := time.HourOfDayCollection{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(time.HourOfDayCollection{Id: testId})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[]}`, string(data), "empty encodes as []")
}

func Test_HourOfDayCollection_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewHourOfDayCollection(12)
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.HourOfDayCollection
		expected []time.HourOfDay
		err      error
	}{
		{name: "hours", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[17,9]}`, expected: []time.HourOfDay{17, 9}},
		{name: "empty", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[]}`, expected: []time.HourOfDay{}},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid.Hours},
		{name: "duplicate leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[9,9]}`, start: valid, expected: valid.Hours, err: time.ErrDuplicateHour},
		{name: "invalid hour leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":[24]}`, start: valid, expected: valid.Hours, err: time.ErrInvalidHourOfDay},
		{name: "string hour", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","hours":["9"]}`, err: time.ErrInvalidHourOfDay},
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

			assert.Equal(tt, tc.expected, actual.Hours)
		})
	}
}

func Test_HourOfDayCollection_BeforeAfter(t *testing.T) {
	c := time.MustNewHourOfDayCollection(9, 17)

	tcs := []struct {
		name          string
		input         time.HourOfDay
		before, after bool
	}{
		{name: "midnight", input: 0, before: true},
		{name: "before earliest", input: 8, before: true},
		{name: "earliest", input: 9},
		{name: "in a gap", input: 12},
		{name: "latest", input: 17},
		{name: "after latest", input: 23, after: true},
		{name: "invalid", input: 24},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, c.Before(tc.input), "Before")
			assert.Equal(tt, tc.after, c.After(tc.input), "After")
		})
	}

	assert.False(t, time.HourOfDayCollection{Id: testId}.Before(0), "empty")
	assert.False(t, time.HourOfDayCollection{Id: testId}.After(23), "empty")

	wrapped := time.HourOfDayCollection{Id: testId}
	assert.NoError(t, wrapped.AddRange(22, 1))
	assert.False(t, wrapped.Before(0), "does not wrap")
	assert.False(t, wrapped.After(23), "does not wrap")
}
