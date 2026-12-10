package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_Month_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		month time.Month
		valid bool
	}{
		{"full name", "September", time.September, true},
		{"lowercase name", "SEPTEMBER", time.September, true},
		{"abbreviation", "sep", time.September, true},
		{"short name", "Sept", time.Month{}, false},
		{"number", "9", time.Month{}, false},
		{"leading space", " September", time.Month{}, false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			m, err := time.ParseMonth(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.month, m)
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidMonth)
			}
		})
	}
}

func Test_Month_Number(t *testing.T) {
	assert.Equal(t, 1, time.January.Number())
	assert.Equal(t, 12, time.December.Number())
	assert.Equal(t, 0, time.Month{}.Number())
}

func Test_Month_Validate(t *testing.T) {
	assert.NoError(t, time.September.Validate())
	assert.ErrorIs(t, time.Month{}.Validate(), time.ErrInvalidMonth)
	assert.ErrorIs(t, time.Month{Name: "September", Abbreviation: "Oct"}.Validate(), time.ErrInvalidMonth)
	assert.ErrorIs(t, time.Month{Name: "Sept", Abbreviation: "Sep"}.Validate(), time.ErrInvalidMonth)
}

func Test_Month_JSON(t *testing.T) {
	data, err := json.Marshal(time.September)
	assert.NoError(t, err)
	assert.Equal(t, `"September"`, string(data))

	var decoded time.Month
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, time.September, decoded)

	assert.NoError(t, json.Unmarshal([]byte(`"mar"`), &decoded))
	assert.Equal(t, time.March, decoded)
}

func Test_DayOfWeek_Parse(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		day   time.DayOfWeek
		valid bool
	}{
		{"full name", "Monday", time.Monday, true},
		{"lowercase name", "MONDAY", time.Monday, true},
		{"abbreviation", "fri", time.Friday, true},
		{"short name", "Tues", time.DayOfWeek{}, false},
		{"number", "1", time.DayOfWeek{}, false},
		{"leading space", " Monday", time.DayOfWeek{}, false},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			d, err := time.ParseDayOfWeek(tc.input)

			if tc.valid {
				assert.NoError(tt, err)
				assert.Equal(tt, tc.day, d)
			} else {
				assert.ErrorIs(tt, err, time.ErrInvalidDayOfWeek)
			}
		})
	}
}

func Test_DayOfWeek_Number(t *testing.T) {
	assert.Equal(t, 1, time.Monday.Number())
	assert.Equal(t, 7, time.Sunday.Number())
	assert.Equal(t, 0, time.DayOfWeek{}.Number())
}

func Test_DayOfWeek_Validate(t *testing.T) {
	assert.NoError(t, time.Monday.Validate())
	assert.ErrorIs(t, time.DayOfWeek{}.Validate(), time.ErrInvalidDayOfWeek)
	assert.ErrorIs(t, time.DayOfWeek{Name: "Monday", Abbreviation: "Tue"}.Validate(), time.ErrInvalidDayOfWeek)
}

func Test_DayOfWeek_JSON(t *testing.T) {
	data, err := json.Marshal(time.Monday)
	assert.NoError(t, err)
	assert.Equal(t, `"Monday"`, string(data))

	var decoded time.DayOfWeek
	assert.NoError(t, json.Unmarshal([]byte(`"sun"`), &decoded))
	assert.Equal(t, time.Sunday, decoded)
}
