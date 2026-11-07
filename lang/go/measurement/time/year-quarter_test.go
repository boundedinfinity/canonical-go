package time_test

import (
	"encoding/json"
	"testing"
	gotime "time"

	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_ParseYearQuarter(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected time.YearQuarter
		err      error
	}{
		{name: "modern", input: "2026-Q2", expected: time.YearQuarter{Year: 2026, Quarter: time.Q2}},
		{name: "lowercase q", input: "2026-q4", expected: time.YearQuarter{Year: 2026, Quarter: time.Q4}},
		{name: "year 0", input: "0-Q1", expected: time.YearQuarter{Year: 0, Quarter: time.Q1}},
		{name: "negative year", input: "-500-Q3", expected: time.YearQuarter{Year: -500, Quarter: time.Q3}},
		{name: "empty", input: "", err: time.ErrInvalidYearQuarter},
		{name: "no separator", input: "2026Q2", err: time.ErrInvalidYearQuarter},
		{name: "space separator", input: "2026 Q2", err: time.ErrInvalidYearQuarter},
		{name: "quarter first", input: "Q2-2026", err: time.ErrInvalidYearQuarter},
		{name: "number quarter", input: "2026-2", err: time.ErrInvalidYearQuarter},
		{name: "plus year", input: "+2026-Q2", err: time.ErrInvalidYearQuarter},
		{name: "quarter out of range", input: "2026-Q5", err: time.ErrQuarter},
		{name: "quarter zero", input: "2026-Q0", err: time.ErrInvalidQuarter},
		{name: "year overflow", input: "99999999999999999999-Q1", err: time.ErrYear},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := time.ParseYearQuarter(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.ErrorIs(tt, err, time.ErrInvalidYearQuarter)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_YearQuarter_String(t *testing.T) {
	assert.Equal(t, "2026-Q2", time.MustNewYearQuarter(2026, time.Q2).String())
	assert.Equal(t, "-500-Q1", time.MustNewYearQuarter(-500, time.Q1).String())

	for _, s := range []string{"2026-Q2", "0-Q4", "-500-Q1"} {
		assert.Equal(t, s, time.MustParseYearQuarter(s).String(), "round-trips")
	}
}

func Test_YearQuarter_Compare(t *testing.T) {
	tcs := []struct {
		name     string
		a, b     string
		expected int
	}{
		{name: "same", a: "2026-Q2", b: "2026-Q2", expected: 0},
		{name: "earlier quarter", a: "2026-Q1", b: "2026-Q2", expected: -1},
		{name: "later quarter", a: "2026-Q4", b: "2026-Q3", expected: 1},
		{name: "year wins over quarter", a: "2026-Q4", b: "2027-Q1", expected: -1},
		{name: "negative years", a: "-500-Q4", b: "-499-Q1", expected: -1},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			a, b := time.MustParseYearQuarter(tc.a), time.MustParseYearQuarter(tc.b)

			assert.Equal(tt, tc.expected, a.Compare(b))
			assert.Equal(tt, -tc.expected, b.Compare(a), "antisymmetric")
		})
	}
}

func Test_YearQuarter_Validate(t *testing.T) {
	assert.NoError(t, time.MustNewYearQuarter(2026, time.Q2).Validate())

	err := time.ZeroYearQuarter.Validate()
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarter)
	assert.ErrorIs(t, err, time.ErrQuarter)
	assert.ErrorIs(t, err, time.ErrInvalidQuarter)

	_, err = time.NewYearQuarter(2026, time.Quarter(5))
	assert.ErrorIs(t, err, time.ErrQuarter)

	assert.Panics(t, func() { time.MustNewYearQuarter(2026, time.ZeroQuarter) })
}

func Test_YearQuarterOf(t *testing.T) {
	assert.Equal(t, time.MustParseYearQuarter("2026-Q4"), time.YearQuarterOf(gotime.Date(2026, 11, 7, 12, 0, 0, 0, gotime.UTC)))

	// 23:30 on Dec 31 in UTC-5 is already 2027-Q1 in UTC; the year and quarter
	// in t's own location are kept.
	loc := gotime.FixedZone("", -5*60*60)
	assert.Equal(t, time.MustParseYearQuarter("2026-Q4"), time.YearQuarterOf(gotime.Date(2026, 12, 31, 23, 30, 0, 0, loc)))
}

func Test_YearQuarter_JSON(t *testing.T) {
	type wrapper struct {
		In time.YearQuarter `json:"in"`
	}

	expected := wrapper{In: time.MustParseYearQuarter("2026-Q2")}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"in":"2026-Q2"}`, string(data))

	var actual wrapper
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"in":"2026Q2"}`), &actual), time.ErrInvalidYearQuarter)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"in":{"year":2026,"quarter":"Q2"}}`), &actual), time.ErrInvalidYearQuarter)
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`{"in":null}`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")

	_, err = json.Marshal(wrapper{})
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarter, "an unset YearQuarter is not encoded")
}

func Test_YearQuarter_Text(t *testing.T) {
	m := map[time.YearQuarter]string{
		time.MustParseYearQuarter("2026-Q2"): "a",
		time.MustParseYearQuarter("-500-Q1"): "b",
	}

	data, err := json.Marshal(m)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"2026-Q2":"a","-500-Q1":"b"}`, string(data))

	var actual map[time.YearQuarter]string
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, m, actual)
}
