package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Week_Default(t *testing.T) {
	week := time.Week{}

	assert.Equal(t, time.Monday, week.First())
	assert.Equal(t, time.Sunday, week.Last())

	days := week.Days()
	assert.Len(t, days, 7)
	assert.Equal(t, time.Monday, days[0])
	assert.Equal(t, time.Sunday, days[6])
	assert.True(t, week.Equal(time.DefaultWeek))
}

func Test_Week_CustomFirst(t *testing.T) {
	week := time.MustNewWeek(optioner.Some(time.Wednesday))

	assert.Equal(t, time.Wednesday, week.First())
	assert.Equal(t, time.Tuesday, week.Last())

	days := week.Days()
	assert.Equal(t, time.Wednesday, days[0])
	assert.Equal(t, time.Tuesday, days[6])

	assert.Equal(t, 1, week.Position(time.Wednesday))
	assert.Equal(t, 7, week.Position(time.Tuesday))
	assert.Equal(t, 0, week.Position(time.DayOfWeek{}))
	assert.Equal(t, -1, week.Compare(time.Wednesday, time.Thursday))
	assert.Equal(t, 1, week.Compare(time.Thursday, time.Wednesday))

	assert.False(t, week.Equal(time.Week{}))
}

func Test_Week_JSON(t *testing.T) {
	week := time.MustNewWeek(optioner.Some(time.Wednesday))

	data, err := json.Marshal(week)
	assert.NoError(t, err)

	var decoded time.Week
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.True(t, week.Equal(decoded))

	assert.NoError(t, json.Unmarshal([]byte(`{}`), &decoded))
	assert.Equal(t, time.Monday, decoded.First())
}

func Test_ClockFormat_FormatHour(t *testing.T) {
	tcs := []struct {
		name     string
		cycle    string
		hour     int
		expected string
	}{
		{"h12 midnight", "h12", 0, "12 AM"},
		{"h12 noon", "h12", 12, "12 PM"},
		{"h12 afternoon", "h12", 13, "1 PM"},
		{"h11 midnight", "h11", 0, "0 AM"},
		{"h11 noon", "h11", 12, "0 PM"},
		{"h11 afternoon", "h11", 13, "1 PM"},
		{"h23 midnight", "h23", 0, "00"},
		{"h23 afternoon", "h23", 13, "13"},
		{"h24 midnight", "h24", 0, "24"},
		{"h24 afternoon", "h24", 13, "13"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			name := "12-hour"
			if tc.cycle == "h23" || tc.cycle == "h24" {
				name = "24-hour"
			}

			format := time.MustNewClockFormat(name, tc.cycle)
			text, err := format.FormatHour(time.HourOfDay{Hour: tc.hour})
			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, text)

			back, err := format.ParseHour(text)
			assert.NoError(tt, err)
			assert.Equal(tt, tc.hour, back.Hour)
		})
	}
}

func Test_ClockFormat_ParseHour(t *testing.T) {
	h12 := time.MustNewClockFormat("12-hour", "h12")
	h24 := time.MustNewClockFormat("24-hour", "h24")

	for _, input := range []string{"0 AM", "13 PM", "1PM", "nope"} {
		_, err := h12.ParseHour(input)
		assert.ErrorIs(t, err, time.ErrInvalidClockFormat, input)
	}

	for _, input := range []string{"0", "25", "nope"} {
		_, err := h24.ParseHour(input)
		assert.ErrorIs(t, err, time.ErrInvalidClockFormat, input)
	}

	hour, err := h24.ParseHour("24")
	assert.NoError(t, err)
	assert.Equal(t, 0, hour.Hour)

	_, err = h12.FormatHour(time.HourOfDay{Hour: 24})
	assert.ErrorIs(t, err, time.ErrInvalidClockFormat)
}

func Test_ClockFormat_Validate(t *testing.T) {
	assert.NoError(t, time.MustNewClockFormat("24-hour", "h23").Validate())
	assert.ErrorIs(t, time.ClockFormat{Name: "12-hour", HourCycle: "h23"}.Validate(), time.ErrInvalidClockFormat)
	assert.ErrorIs(t, time.ClockFormat{Name: "24-hour", HourCycle: "h12"}.Validate(), time.ErrInvalidClockFormat)
	assert.ErrorIs(t, time.ClockFormat{Name: "13-hour", HourCycle: "h23"}.Validate(), time.ErrInvalidClockFormat)
	assert.ErrorIs(t, time.ClockFormat{Name: "24-hour", HourCycle: "h25"}.Validate(), time.ErrInvalidClockFormat)
}

func Test_HourOfDay(t *testing.T) {
	assert.NoError(t, time.HourOfDay{Hour: 0}.Validate())
	assert.NoError(t, time.HourOfDay{Hour: 23}.Validate())
	assert.ErrorIs(t, time.HourOfDay{Hour: -1}.Validate(), time.ErrInvalidHourOfDay)
	assert.ErrorIs(t, time.HourOfDay{Hour: 24}.Validate(), time.ErrInvalidHourOfDay)

	data, err := json.Marshal(time.HourOfDay{Hour: 9})
	assert.NoError(t, err)
	assert.Equal(t, `{"hour":9}`, string(data))

	var decoded time.HourOfDay
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, 9, decoded.Hour)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"hour":24}`), &decoded), time.ErrInvalidHourOfDay)
}
