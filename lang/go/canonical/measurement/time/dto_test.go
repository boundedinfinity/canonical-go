package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_DTOs(t *testing.T) {
	t.Run("day of week collection", func(t *testing.T) {
		model := time.MustNewDayOfWeekCollection([]time.DayOfWeek{time.Monday})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Days, back.Days)

		dto.Id = id.Random()
		dto.Id[0] = 0xff
		dto.Id[6] = 0x00
		assert.ErrorIs(t, dto.Validate(), time.ErrInvalidDayOfWeekCollection)
	})

	t.Run("month collection", func(t *testing.T) {
		model := time.MustNewMonthCollection([]time.Month{time.March})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Months, back.Months)
	})

	t.Run("quarter collection", func(t *testing.T) {
		model := time.MustNewQuarterCollection([]time.Quarter{time.Q2})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Quarters, back.Quarters)
	})

	t.Run("year collection", func(t *testing.T) {
		model := time.MustNewYearCollection([]time.Year{time.NewYear(2026)})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Years, back.Years)
	})

	t.Run("year quarter collection", func(t *testing.T) {
		model := time.MustNewYearQuarterCollection([]time.YearQuarter{time.MustParseYearQuarter("2026-Q2")})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.YearQuarters, back.YearQuarters)
	})

	t.Run("hour of day collection", func(t *testing.T) {
		model := time.MustNewHourOfDayCollection([]time.HourOfDay{{Hour: 9}})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Hours, back.Hours)
	})

	t.Run("hour of day range", func(t *testing.T) {
		model := time.MustNewHourOfDayRange(time.HourOfDay{Hour: 9}, time.HourOfDay{Hour: 17})
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Start, back.Start)
	})

	t.Run("time zone", func(t *testing.T) {
		model := time.MustParseTimeZone("America/Chicago")
		dto := model.ToDto()
		assert.NoError(t, dto.Validate())

		back, err := dto.ToModel()
		assert.NoError(t, err)
		assert.Equal(t, model.Identifier, back.Identifier)

		data, err := json.Marshal(dto)
		assert.NoError(t, err)
		assert.Contains(t, string(data), "America/Chicago")
	})
}
