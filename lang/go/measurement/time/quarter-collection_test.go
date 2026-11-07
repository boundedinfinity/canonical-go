package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_QuarterCollection_AddQuarter(t *testing.T) {
	c := time.QuarterCollection{Id: testId}

	assert.NoError(t, c.AddQuarter(time.Q3))
	assert.NoError(t, c.AddQuarter(time.Q1))
	assert.NoError(t, c.AddQuarter(time.Q3), "adding a present quarter does nothing")
	assert.Equal(t, []time.Quarter{time.Q1, time.Q3}, c.Quarters, "in order, no repeats")

	assert.ErrorIs(t, c.AddQuarter(time.ZeroQuarter), time.ErrInvalidQuarter)
	assert.ErrorIs(t, c.AddQuarter(time.Quarter(5)), time.ErrInvalidQuarter)
	assert.Equal(t, []time.Quarter{time.Q1, time.Q3}, c.Quarters, "invalid quarters are not added")
}

func Test_QuarterCollection_AddRange(t *testing.T) {
	tcs := []struct {
		name       string
		start, end time.Quarter
		expected   []time.Quarter
	}{
		{name: "first half", start: time.Q1, end: time.Q2, expected: []time.Quarter{time.Q1, time.Q2}},
		{name: "single quarter", start: time.Q3, end: time.Q3, expected: []time.Quarter{time.Q3}},
		{name: "whole year", start: time.Q1, end: time.Q4, expected: time.QuartersOfYear},
		{name: "wraps past Q4", start: time.Q4, end: time.Q1, expected: []time.Quarter{time.Q1, time.Q4}},
		{name: "wraps to the whole year", start: time.Q2, end: time.Q1, expected: time.QuartersOfYear},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			c := time.QuarterCollection{Id: testId}

			assert.NoError(tt, c.AddRange(tc.start, tc.end))
			assert.Equal(tt, tc.expected, c.Quarters)
			assert.NoError(tt, c.Validate())
		})
	}
}

func Test_QuarterCollection_AddRange_Invalid(t *testing.T) {
	c := time.MustNewQuarterCollection(time.Q2)

	assert.ErrorIs(t, c.AddRange(time.ZeroQuarter, time.Q3), time.ErrInvalidQuarter)
	assert.ErrorIs(t, c.AddRange(time.Q1, time.Quarter(5)), time.ErrInvalidQuarter)
	assert.Equal(t, []time.Quarter{time.Q2}, c.Quarters, "nothing is added")
}

func Test_QuarterCollection_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.QuarterCollection
		errs  []error
	}{
		{name: "empty", input: time.QuarterCollection{Id: testId}},
		{name: "valid", input: time.QuarterCollection{Id: testId, Quarters: []time.Quarter{time.Q1, time.Q4}}},
		{
			name:  "invalid quarter",
			input: time.QuarterCollection{Id: testId, Quarters: []time.Quarter{time.Q1, time.ZeroQuarter}},
			errs:  []error{time.ErrInvalidQuarterCollection, time.ErrQuarters, time.ErrInvalidQuarter},
		},
		{
			name:  "duplicate quarter",
			input: time.QuarterCollection{Id: testId, Quarters: []time.Quarter{time.Q1, time.Q2, time.Q1}},
			errs:  []error{time.ErrInvalidQuarterCollection, time.ErrQuarters, time.ErrDuplicateQuarter},
		},
		{
			name:  "every failure is reported",
			input: time.QuarterCollection{Id: testId, Quarters: []time.Quarter{time.Q3, time.Q3, time.Quarter(9)}},
			errs:  []error{time.ErrDuplicateQuarter, time.ErrInvalidQuarter},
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

func Test_NewQuarterCollection(t *testing.T) {
	actual, err := time.NewQuarterCollection(time.Q3, time.Q1, time.Q3)
	assert.NoError(t, err)
	assert.Equal(t, []time.Quarter{time.Q1, time.Q3}, actual.Quarters)

	actual, err = time.NewQuarterCollection()
	assert.NoError(t, err)
	assert.Empty(t, actual.Quarters)

	_, err = time.NewQuarterCollection(time.Q1, time.ZeroQuarter)
	assert.ErrorIs(t, err, time.ErrInvalidQuarter)

	assert.Panics(t, func() { time.MustNewQuarterCollection(time.Quarter(5)) })
}

func Test_QuarterCollection_JSON(t *testing.T) {
	expected := time.MustNewQuarterCollection(time.Q1, time.Q3)
	expected.Id = testId

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":["Q1","Q3"]}`, string(data))

	actual := time.QuarterCollection{Id: testId}
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(time.QuarterCollection{Id: testId})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":[]}`, string(data), "empty encodes as []")
}

func Test_QuarterCollection_UnmarshalJSON(t *testing.T) {
	valid := time.MustNewQuarterCollection(time.Q2)
	valid.Id = testId

	tcs := []struct {
		name     string
		input    string
		start    time.QuarterCollection
		expected []time.Quarter
		err      error
	}{
		{name: "quarters", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":["q4","Q1"]}`, expected: []time.Quarter{time.Q4, time.Q1}},
		{name: "empty", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":[]}`, expected: []time.Quarter{}},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid.Quarters},
		{name: "duplicate leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":["Q1","q1"]}`, start: valid, expected: valid.Quarters, err: time.ErrDuplicateQuarter},
		{name: "invalid quarter leaves value unchanged", input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","quarters":["Q5"]}`, start: valid, expected: valid.Quarters, err: time.ErrInvalidQuarter},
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

			assert.Equal(tt, tc.expected, actual.Quarters)
		})
	}
}

func Test_QuarterCollection_BeforeAfter(t *testing.T) {
	c := time.MustNewQuarterCollection(time.Q2, time.Q3)

	tcs := []struct {
		name          string
		input         time.Quarter
		before, after bool
	}{
		{name: "before earliest", input: time.Q1, before: true},
		{name: "earliest", input: time.Q2},
		{name: "latest", input: time.Q3},
		{name: "after latest", input: time.Q4, after: true},
		{name: "invalid", input: time.ZeroQuarter},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, c.Before(tc.input), "Before")
			assert.Equal(tt, tc.after, c.After(tc.input), "After")
		})
	}

	assert.False(t, time.QuarterCollection{Id: testId}.Before(time.Q1), "empty")
	assert.False(t, time.QuarterCollection{Id: testId}.After(time.Q4), "empty")

	wrapped := time.QuarterCollection{Id: testId}
	assert.NoError(t, wrapped.AddRange(time.Q4, time.Q1))
	assert.False(t, wrapped.Before(time.Q1), "does not wrap")
	assert.False(t, wrapped.After(time.Q4), "does not wrap")
}
