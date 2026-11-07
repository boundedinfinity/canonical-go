package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

// operatingHoursResolvers returns resolvers that find only the days and hours
// of validOperatingHours, plus the time zones in TimeZones.
func operatingHoursResolvers() (resolver.Func[id.ID, time.DayOfWeekCollection], resolver.Func[id.ID, time.HourOfDayRange]) {
	model := validOperatingHours()

	days := resolver.Func[id.ID, time.DayOfWeekCollection](func(key id.ID) (time.DayOfWeekCollection, error) {
		if key == model.Days.Id {
			return model.Days, nil
		}

		return time.DayOfWeekCollection{}, time.ErrNotFound
	})

	hours := resolver.Func[id.ID, time.HourOfDayRange](func(key id.ID) (time.HourOfDayRange, error) {
		if key == model.Hours.Id {
			return model.Hours, nil
		}

		return time.HourOfDayRange{}, time.ErrNotFound
	})

	return days, hours
}

func Test_OperatingHoursDto_round_trip(t *testing.T) {
	model := validOperatingHours()
	model.Clock = optioner.Some(time.ClockFormat24Hour)

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, model.Days.Id, dto.Days)
	assert.Equal(t, model.Hours.Id, dto.Hours)
	assert.Equal(t, "America/New_York", dto.TimeZone)
	assert.Equal(t, model.Clock, dto.Clock)

	days, hours := operatingHoursResolvers()
	actual, err := dto.ToModel(days, hours, time.TimeZones)
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_OperatingHoursDto_Validate(t *testing.T) {
	valid := validOperatingHours().ToDto()

	tcs := []struct {
		name   string
		modify func(*time.OperatingHoursDto)
		errs   []error
	}{
		{name: "valid", modify: func(*time.OperatingHoursDto) {}},
		{name: "zero id", modify: func(d *time.OperatingHoursDto) { d.Id = id.Zero }, errs: []error{time.ErrId}},
		{name: "zero days id", modify: func(d *time.OperatingHoursDto) { d.Days = id.Zero }, errs: []error{time.ErrDays, time.ErrId}},
		{name: "zero hours id", modify: func(d *time.OperatingHoursDto) { d.Hours = id.Zero }, errs: []error{time.ErrHours, time.ErrId}},
		{name: "empty time zone", modify: func(d *time.OperatingHoursDto) { d.TimeZone = "" }, errs: []error{time.ErrTimeZone}},
		{name: "malformed time zone", modify: func(d *time.OperatingHoursDto) { d.TimeZone = "America/New York" }, errs: []error{time.ErrTimeZone}},
		{name: "invalid clock", modify: func(d *time.OperatingHoursDto) { d.Clock = optioner.Some(time.ZeroClockFormat) }, errs: []error{time.ErrClock}},
		{
			name:   "every failure is reported",
			modify: func(d *time.OperatingHoursDto) { *d = time.OperatingHoursDto{} },
			errs:   []error{time.ErrId, time.ErrDays, time.ErrHours, time.ErrTimeZone},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			dto := valid
			tc.modify(&dto)
			err := dto.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, time.ErrInvalidOperatingHours)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_OperatingHoursDto_ToModel_unresolved(t *testing.T) {
	days, hours := operatingHoursResolvers()

	dto := validOperatingHours().ToDto()
	dto.Days = id.New()
	dto.Hours = id.New()
	dto.TimeZone = "Mars/Olympus_Mons"

	_, err := dto.ToModel(days, hours, time.TimeZones)
	assert.ErrorIs(t, err, resolver.ErrResolve)
	assert.ErrorContains(t, err, "days")
	assert.ErrorContains(t, err, "hours")
	assert.ErrorContains(t, err, "time zone")

	_, err = validOperatingHours().ToDto().ToModel(nil, hours, time.TimeZones)
	assert.ErrorIs(t, err, resolver.ErrNoResolver)

	invalid := validOperatingHours().ToDto()
	invalid.Id = id.Zero
	_, err = invalid.ToModel(days, hours, time.TimeZones)
	assert.ErrorIs(t, err, time.ErrId, "the DTO is validated before resolving")
}

func Test_OperatingHoursDto_ToModel_validates_result(t *testing.T) {
	model := validOperatingHours()

	emptyDays := resolver.Func[id.ID, time.DayOfWeekCollection](func(key id.ID) (time.DayOfWeekCollection, error) {
		return time.DayOfWeekCollection{Id: key}, nil
	})
	_, hours := operatingHoursResolvers()

	_, err := model.ToDto().ToModel(emptyDays, hours, time.TimeZones)
	assert.ErrorIs(t, err, time.ErrDays, "a resolved collection with no days fails the at least 1 day rule")
}

func Test_OperatingHoursDto_JSON(t *testing.T) {
	expected := validOperatingHours().ToDto()
	expected.Clock = optioner.Some(time.ClockFormat12Hour)

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d",
		"days": "3f9d2c1e-7a4b-4c8d-9e2f-1b3a5c7d9e0f",
		"hours": "6e8a0c2e-4b6d-4f8a-8c0e-2a4c6e8a0b2d",
		"time-zone": "America/New_York",
		"clock": "12-hour"
	}`, string(data))

	var actual time.OperatingHoursDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"8c1f5a0e-3b6e-4d5f-9a7b-2c4e6f8a0b1d"}`), &actual), time.ErrDays)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
