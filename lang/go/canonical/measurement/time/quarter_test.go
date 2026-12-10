package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_Quarter_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		valid bool
	}{
		{"q1", "Q1", true},
		{"lowercase", "q3", true},
		{"number", "3", false},
		{"words", "Quarter 1", false},
		{"leading space", " Q1", false},
		{"q5", "Q5", false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			q, err := time.ParseQuarter(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.input[1]-'0', byte(q.Number))
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidQuarter)
			}
		})
	}
}

func Test_Quarter_Months(t *testing.T) {
	assert.Equal(t, time.April, time.Q2.StartMonth())
	assert.Equal(t, []time.Month{time.April, time.May, time.June}, time.Q2.Months())
	assert.Equal(t, time.October, time.Q4.StartMonth())
}

func Test_Quarter_Validate(t *testing.T) {
	assert.NoError(t, time.Q1.Validate())
	assert.ErrorIs(t, time.Quarter{Number: 0}.Validate(), time.ErrInvalidQuarter)
	assert.ErrorIs(t, time.Quarter{Number: 5}.Validate(), time.ErrInvalidQuarter)
}

func Test_Quarter_JSON(t *testing.T) {
	data, err := json.Marshal(time.Q2)
	assert.NoError(t, err)
	assert.Equal(t, `"Q2"`, string(data))

	var decoded time.Quarter
	assert.NoError(t, json.Unmarshal([]byte(`"q4"`), &decoded))
	assert.Equal(t, time.Q4, decoded)
}

func Test_QuarterRange(t *testing.T) {
	r := time.MustParseQuarterRange("q1/Q4")

	assert.True(t, r.Contains(time.Q1))
	assert.True(t, r.Contains(time.Q4))
	assert.True(t, r.Before(time.Quarter{Number: 0}))
	assert.False(t, r.Before(time.Q1))
	assert.True(t, r.After(time.Quarter{Number: 5}))
	assert.True(t, r.Overlaps(time.MustParseQuarterRange("Q4/Q4")))
	assert.False(t, time.MustParseQuarterRange("Q1/Q2").Overlaps(time.MustParseQuarterRange("Q3/Q4")))

	_, err := time.ParseQuarterRange("Q4/Q1")
	assert.ErrorIs(t, err, time.ErrInvalidQuarterRange)

	_, err = time.ParseQuarterRange("Q1-Q4")
	assert.ErrorIs(t, err, time.ErrInvalidQuarterRange)

	data, err := json.Marshal(r)
	assert.NoError(t, err)
	assert.Equal(t, `"Q1/Q4"`, string(data))
}
