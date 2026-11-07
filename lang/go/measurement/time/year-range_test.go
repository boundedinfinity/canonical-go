package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func years(start, end *time.Year) time.YearRange {
	return time.YearRange{Start: optioner.OfPtr(start), End: optioner.OfPtr(end)}
}

func year(y time.Year) *time.Year {
	return &y
}

func Test_YearRange_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input time.YearRange
		errs  []error
	}{
		{name: "closed", input: years(year(-3000), year(-1200))},
		{name: "single year", input: years(year(0), year(0))},
		{name: "no start", input: years(nil, year(-2500000))},
		{name: "no end", input: years(year(1900), nil)},
		{name: "neither end", input: time.YearRange{}},
		{
			name:  "start after end",
			input: years(year(500), year(-800)),
			errs:  []error{time.ErrInvalidYearRange, time.ErrOrder},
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

func Test_YearRange_Operations(t *testing.T) {
	tcs := []struct {
		name     string
		r        time.YearRange
		input    time.Year
		before   bool
		contains bool
		after    bool
	}{
		{name: "closed before", r: years(year(-3000), year(-1200)), input: -3001, before: true},
		{name: "closed at start", r: years(year(-3000), year(-1200)), input: -3000, contains: true},
		{name: "closed at end", r: years(year(-3000), year(-1200)), input: -1200, contains: true},
		{name: "closed after", r: years(year(-3000), year(-1200)), input: -1199, after: true},
		{name: "no start, far past", r: years(nil, year(-2500000)), input: -10000000, contains: true},
		{name: "no start, after", r: years(nil, year(-2500000)), input: -2499999, after: true},
		{name: "no end, before", r: years(year(1900), nil), input: 1899, before: true},
		{name: "no end, far future", r: years(year(1900), nil), input: 1000000, contains: true},
		{name: "neither end", r: time.YearRange{}, input: 2026, contains: true},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.before, tc.r.Before(tc.input), "Before")
			assert.Equal(tt, tc.contains, tc.r.Contains(tc.input), "Contains")
			assert.Equal(tt, tc.after, tc.r.After(tc.input), "After")
		})
	}
}

func Test_YearRange_Overlaps(t *testing.T) {
	r := years(year(500), year(1500))

	tcs := []struct {
		name     string
		a, b     time.YearRange
		expected bool
	}{
		{name: "entirely before", a: r, b: years(year(-800), year(499))},
		{name: "touches start", a: r, b: years(year(-800), year(500)), expected: true},
		{name: "inside", a: r, b: years(year(1300), year(1400)), expected: true},
		{name: "touches end", a: r, b: years(year(1500), year(1900)), expected: true},
		{name: "entirely after", a: r, b: years(year(1501), year(1900))},
		{name: "no start reaching in", a: r, b: years(nil, year(600)), expected: true},
		{name: "no start ending before", a: r, b: years(nil, year(499))},
		{name: "no end starting inside", a: r, b: years(year(1400), nil), expected: true},
		{name: "no end starting after", a: r, b: years(year(1501), nil)},
		{name: "both ongoing", a: years(year(1900), nil), b: years(year(2000), nil), expected: true},
		{name: "both without start", a: years(nil, year(0)), b: years(nil, year(-5000)), expected: true},
		{name: "opposite open ends apart", a: years(nil, year(0)), b: years(year(1), nil)},
		{name: "opposite open ends touching", a: years(nil, year(0)), b: years(year(0), nil), expected: true},
		{name: "neither end", a: time.YearRange{}, b: r, expected: true},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.expected, tc.a.Overlaps(tc.b))
			assert.Equal(tt, tc.expected, tc.b.Overlaps(tc.a), "symmetric")
		})
	}
}

func Test_NewYearRange(t *testing.T) {
	actual, err := time.NewYearRange(optioner.Some(time.Year(1900)), optioner.None[time.Year]())
	assert.NoError(t, err)
	assert.Equal(t, time.Year(1900), actual.Start.Get())
	assert.False(t, actual.End.Defined())

	_, err = time.NewYearRange(optioner.Some(time.Year(10)), optioner.Some(time.Year(1)))
	assert.ErrorIs(t, err, time.ErrOrder)

	assert.Panics(t, func() { time.MustNewYearRange(optioner.Some(time.Year(10)), optioner.Some(time.Year(1))) })
}

func Test_YearRange_JSON(t *testing.T) {
	tcs := []struct {
		name     string
		input    time.YearRange
		expected string
	}{
		{name: "closed", input: years(year(-3000), year(-1200)), expected: `{"start":-3000,"end":-1200}`},
		{name: "no start", input: years(nil, year(-2500000)), expected: `{"end":-2500000}`},
		{name: "no end", input: years(year(1900), nil), expected: `{"start":1900}`},
		{name: "year 0 is kept", input: years(year(0), year(0)), expected: `{"start":0,"end":0}`},
		{name: "neither end", input: time.YearRange{}, expected: `{}`},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual time.YearRange
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}

	valid := years(year(1), year(2))
	actual := valid
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"start":10,"end":1}`), &actual), time.ErrOrder)
	assert.Equal(t, valid, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, valid, actual, "null leaves the value unchanged")
}
