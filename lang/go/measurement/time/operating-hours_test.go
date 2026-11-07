package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

var (
	weekdaysId   = id.MustParse("3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f")
	nineToFiveId = id.MustParse("6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d")
)

func weekdays() time.DayOfWeekCollection {
	days := time.DayOfWeekCollection{Id: weekdaysId}
	days.AddRange(time.Monday, time.Friday)
	return days
}

func validOperatingHours() time.OperatingHours {
	return time.OperatingHours{
		Id:       testId,
		Days:     weekdays(),
		Hours:    time.HourOfDayRange{Id: nineToFiveId, Start: 9, End: 16},
		TimeZone: validTimeZone(),
	}
}

func Test_OperatingHours_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		modify func(*time.OperatingHours)
		errs   []error
	}{
		{name: "valid", modify: func(*time.OperatingHours) {}},
		{name: "with clock", modify: func(h *time.OperatingHours) { h.Clock = optioner.Some(time.ClockFormat12Hour) }},
		{name: "single day", modify: func(h *time.OperatingHours) { h.Days = time.MustNewDayOfWeekCollection(time.Saturday) }},
		{name: "single hour", modify: func(h *time.OperatingHours) { h.Hours = time.MustNewHourOfDayRange(12, 12) }},
		{name: "until midnight", modify: func(h *time.OperatingHours) { h.Hours = time.MustNewHourOfDayRange(9, 23) }},
		{name: "24 hours", modify: func(h *time.OperatingHours) { h.Hours = time.MustNewHourOfDayRange(0, 23) }},
		{
			name:   "zero id",
			modify: func(h *time.OperatingHours) { h.Id = id.Zero },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrId},
		},
		{
			name:   "no days",
			modify: func(h *time.OperatingHours) { h.Days = time.DayOfWeekCollection{Id: weekdaysId} },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrDays},
		},
		{
			name:   "invalid days",
			modify: func(h *time.OperatingHours) { h.Days.Days = append(h.Days.Days, time.Monday) },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrDays, time.ErrDuplicateDay},
		},
		{
			name:   "overnight does not wrap",
			modify: func(h *time.OperatingHours) { h.Hours = time.HourOfDayRange{Id: nineToFiveId, Start: 18, End: 2} },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrHours, time.ErrInvalidHourOfDayRange, time.ErrOrder},
		},
		{
			name:   "invalid hour",
			modify: func(h *time.OperatingHours) { h.Hours = time.HourOfDayRange{Id: nineToFiveId, Start: 9, End: 24} },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrHours, time.ErrInvalidHourOfDay},
		},
		{
			name:   "nested entity without an id",
			modify: func(h *time.OperatingHours) { h.Hours.Id = id.Zero },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrHours, time.ErrId},
		},
		{
			name:   "missing time zone",
			modify: func(h *time.OperatingHours) { h.TimeZone = time.TimeZone{} },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrTimeZone, time.ErrInvalidTimeZone},
		},
		{
			name:   "invalid clock",
			modify: func(h *time.OperatingHours) { h.Clock = optioner.Some(time.ZeroClockFormat) },
			errs:   []error{time.ErrInvalidOperatingHours, time.ErrClock, time.ErrInvalidClockFormat},
		},
		{
			name: "every failure is reported",
			modify: func(h *time.OperatingHours) {
				*h = time.OperatingHours{Hours: time.HourOfDayRange{Id: nineToFiveId, Start: 9, End: 24}}
			},
			errs: []error{time.ErrId, time.ErrDays, time.ErrHours, time.ErrTimeZone},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			hours := validOperatingHours()
			tc.modify(&hours)
			err := hours.Validate()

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

func Test_OperatingHours_Contains(t *testing.T) {
	hours := validOperatingHours()

	tcs := []struct {
		name     string
		day      time.DayOfWeek
		hour     time.HourOfDay
		expected bool
	}{
		{name: "weekday opening hour", day: time.Monday, hour: 9, expected: true},
		{name: "weekday midday", day: time.Wednesday, hour: 12, expected: true},
		{name: "weekday last open hour", day: time.Friday, hour: 16, expected: true},
		{name: "weekday before opening", day: time.Monday, hour: 8},
		{name: "weekday closing hour", day: time.Friday, hour: 17},
		{name: "weekday midnight", day: time.Tuesday, hour: 0},
		{name: "weekend during open hours", day: time.Saturday, hour: 12},
		{name: "invalid day", day: time.ZeroDayOfWeek, hour: 12},
		{name: "out of range day", day: time.DayOfWeek(8), hour: 12},
		{name: "out of range hour", day: time.Monday, hour: 24},
		{name: "negative hour", day: time.Monday, hour: -1},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			assert.Equal(tt, tc.expected, hours.Contains(tc.day, tc.hour))
		})
	}
}

func Test_OperatingHours_Contains_AllDay(t *testing.T) {
	allDay := validOperatingHours()
	allDay.Days = time.MustNewDayOfWeekCollection(time.Sunday)
	allDay.Hours = time.MustNewHourOfDayRange(0, 23)

	assert.True(t, allDay.Contains(time.Sunday, 0))
	assert.True(t, allDay.Contains(time.Sunday, 23))
	assert.False(t, allDay.Contains(time.Monday, 0))
}

func Test_NewOperatingHours(t *testing.T) {
	tz, ok := time.TimeZones.Get("America/Chicago")
	assert.True(t, ok)

	nineToFive := time.MustNewHourOfDayRange(9, 16)

	actual, err := time.NewOperatingHours(weekdays(), nineToFive, tz, time.ZeroClockFormat)
	assert.NoError(t, err)
	assert.Equal(t, nineToFive, actual.Hours)
	assert.False(t, actual.Clock.Defined(), "zero clock is treated as not present")

	actual, err = time.NewOperatingHours(weekdays(), nineToFive, tz, time.ClockFormat24Hour)
	assert.NoError(t, err)
	assert.Equal(t, time.ClockFormat24Hour, actual.Clock.Get())

	assert.False(t, actual.Id.IsZero(), "gets a new ID")

	_, err = time.NewOperatingHours(time.DayOfWeekCollection{Id: weekdaysId}, nineToFive, tz, time.ZeroClockFormat)
	assert.ErrorIs(t, err, time.ErrDays)

	assert.Panics(t, func() {
		time.MustNewOperatingHours(weekdays(), time.HourOfDayRange{Id: nineToFiveId, Start: 18, End: 2}, tz, time.ZeroClockFormat)
	})
}

func Test_OperatingHours_JSON(t *testing.T) {
	expected := validOperatingHours()
	expected.Clock = optioner.Some(time.ClockFormat12Hour)

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d",
		"days": {"id": "3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f", "days": ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday"]},
		"hours": {"id": "6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d", "start": 9, "end": 16},
		"time-zone": {
			"identifier": "America/New_York",
			"name": "Eastern Standard Time",
			"abbreviation": "EST",
			"utc-offset": "-05:00"
		},
		"clock": "12-hour"
	}`, string(data))

	var actual time.OperatingHours
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(validOperatingHours())
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "clock", "absent clock is omitted")
}

func Test_OperatingHours_UnmarshalJSON(t *testing.T) {
	valid := validOperatingHours()
	tz := `{"identifier":"America/New_York","name":"Eastern Standard Time","abbreviation":"EST","utc-offset":"-05:00"}`

	tcs := []struct {
		name     string
		input    string
		start    time.OperatingHours
		expected time.OperatingHours
		err      error
	}{
		{
			name:     "valid",
			input:    `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":["mon","tue","wed","thu","fri"]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":9,"end":16},"time-zone":` + tz + `}`,
			expected: valid,
		},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid},
		{
			name:     "no days leaves value unchanged",
			input:    `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":[]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":9,"end":16},"time-zone":` + tz + `}`,
			start:    valid,
			expected: valid,
			err:      time.ErrDays,
		},
		{
			name:  "missing time zone",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":["Mon"]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":9,"end":16}}`,
			err:   time.ErrTimeZone,
		},
		{
			name:  "overnight hours",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":["Fri"]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":18,"end":2},"time-zone":` + tz + `}`,
			err:   time.ErrOrder,
		},
		{
			name:  "invalid hour",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":["Mon"]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":9,"end":24},"time-zone":` + tz + `}`,
			err:   time.ErrInvalidHourOfDay,
		},
		{
			name:  "invalid clock",
			input: `{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d","days":{"id":"3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f","days":["Mon"]},"hours":{"id":"6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d","start":9,"end":16},"time-zone":` + tz + `,"clock":"24h"}`,
			err:   time.ErrInvalidClockFormat,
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

			assert.Equal(tt, tc.expected, actual)
		})
	}
}
