package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_DayOfWeekCollection(t *testing.T) {
	collection, err := time.NewDayOfWeekCollection([]time.DayOfWeek{time.Friday, time.Monday})
	assert.NoError(t, err)
	assert.False(t, collection.Id.IsZero())
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Friday}, collection.Days)

	assert.NoError(t, collection.AddDay(time.Monday))
	assert.Len(t, collection.Days, 2)

	assert.NoError(t, collection.AddRange(time.Friday, time.Monday))
	assert.Equal(t, []time.DayOfWeek{time.Monday, time.Friday, time.Saturday, time.Sunday}, collection.Days)

	// AddRange wraps past Sunday and does not wrap the Before/After checks.
	for _, day := range time.DaysOfWeek {
		assert.False(t, collection.Before(day), day.String())
		assert.False(t, collection.After(day), day.String())
	}

	err = collection.AddRange(time.DayOfWeek{}, time.Monday)
	assert.Error(t, err)

	assert.ErrorIs(t, time.DayOfWeekCollection{Days: []time.DayOfWeek{time.Monday, time.Monday}}.Validate(), time.ErrInvalidDayOfWeekCollection)
	assert.ErrorIs(t, time.DayOfWeekCollection{Id: testId, Days: []time.DayOfWeek{{}}}.Validate(), time.ErrInvalidDayOfWeekCollection)
}

func Test_DayOfWeekCollection_JSON(t *testing.T) {
	collection := time.MustNewDayOfWeekCollection([]time.DayOfWeek{time.Monday, time.Friday})

	data, err := json.Marshal(collection)
	assert.NoError(t, err)

	var decoded time.DayOfWeekCollection
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, collection.Days, decoded.Days)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"days":["Monday","Monday"]}`), &decoded), time.ErrInvalidDayOfWeekCollection)
}

func Test_MonthCollection(t *testing.T) {
	collection := time.MustNewMonthCollection([]time.Month{time.November, time.January, time.February, time.December})
	assert.Equal(t, []time.Month{time.January, time.February, time.November, time.December}, collection.Months)

	assert.NoError(t, collection.AddRange(time.November, time.February))
	assert.Len(t, collection.Months, 4)

	for _, month := range time.MonthsOfYear {
		assert.False(t, collection.Before(month), month.String())
		assert.False(t, collection.After(month), month.String())
	}

	assert.True(t, time.MustNewMonthCollection([]time.Month{time.March}).Contains(time.March))
	assert.False(t, time.MustNewMonthCollection([]time.Month{time.March}).Contains(time.April))
	assert.False(t, time.MustNewMonthCollection([]time.Month{time.March}).Contains(time.Month{}))
	assert.False(t, time.MonthCollection{}.Before(time.March))
	assert.False(t, time.MonthCollection{}.After(time.March))

	err := collection.AddRange(time.Month{}, time.February)
	assert.Error(t, err)

	assert.ErrorIs(t, time.MonthCollection{Months: []time.Month{time.March, time.March}}.Validate(), time.ErrInvalidMonthCollection)
}

func Test_MonthCollection_JSON(t *testing.T) {
	collection := time.MustNewMonthCollection([]time.Month{time.March})

	data, err := json.Marshal(collection)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"March"`)

	var decoded time.MonthCollection
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, collection.Months, decoded.Months)
}

func Test_QuarterCollection(t *testing.T) {
	collection := time.MustNewQuarterCollection(nil)
	assert.NoError(t, collection.AddRange(time.Q1, time.Q4))
	assert.Equal(t, []time.Quarter{time.Q1, time.Q2, time.Q3, time.Q4}, collection.Quarters)

	assert.NoError(t, collection.AddRange(time.Q4, time.Q1))
	assert.Len(t, collection.Quarters, 4)

	for _, quarter := range time.QuartersOfYear {
		assert.False(t, collection.Before(quarter))
		assert.False(t, collection.After(quarter))
	}

	assert.True(t, time.MustNewQuarterCollection([]time.Quarter{time.Q2}).Before(time.Q1))
	assert.True(t, time.MustNewQuarterCollection([]time.Quarter{time.Q2}).After(time.Q3))
	assert.False(t, time.QuarterCollection{}.Before(time.Q1))
	assert.False(t, time.QuarterCollection{}.After(time.Q4))

	assert.ErrorIs(t, time.QuarterCollection{Quarters: []time.Quarter{time.Q2, time.Q2}}.Validate(), time.ErrInvalidQuarterCollection)
}

func Test_YearCollection(t *testing.T) {
	collection := time.MustNewYearCollection([]time.Year{time.NewYear(2028), time.NewYear(2026)})
	assert.Equal(t, []time.Year{time.NewYear(2026), time.NewYear(2028)}, collection.Years)

	assert.NoError(t, collection.AddRange(time.NewYear(2026), time.NewYear(2028)))
	assert.Len(t, collection.Years, 3)

	assert.ErrorIs(t, collection.AddRange(time.NewYear(2028), time.NewYear(2026)), time.ErrInvalidYearCollection)

	assert.True(t, collection.Before(time.NewYear(2025)))
	assert.True(t, collection.After(time.NewYear(2029)))
	assert.False(t, time.YearCollection{}.Before(time.NewYear(2020)))
	assert.False(t, time.YearCollection{}.After(time.NewYear(2020)))

	assert.ErrorIs(t, time.YearCollection{Years: []time.Year{time.NewYear(2026), time.NewYear(2026)}}.Validate(), time.ErrInvalidYearCollection)
}

func Test_YearQuarterCollection(t *testing.T) {
	collection := time.MustNewYearQuarterCollection(nil)

	start := time.MustParseYearQuarter("2026-Q3")
	end := time.MustParseYearQuarter("2027-Q1")

	assert.NoError(t, collection.AddRange(start, end))
	assert.Equal(t, []string{"2026-Q3", "2026-Q4", "2027-Q1"}, []string{
		collection.YearQuarters[0].String(),
		collection.YearQuarters[1].String(),
		collection.YearQuarters[2].String(),
	})

	assert.NoError(t, collection.AddYearQuarter(start))
	assert.Len(t, collection.YearQuarters, 3)

	assert.ErrorIs(t, collection.AddRange(end, start), time.ErrInvalidYearQuarterCollection)

	assert.True(t, collection.Before(time.MustParseYearQuarter("2026-Q2")))
	assert.True(t, collection.After(time.MustParseYearQuarter("2027-Q2")))
	assert.False(t, time.YearQuarterCollection{}.Before(start))
	assert.False(t, time.YearQuarterCollection{}.After(start))

	assert.ErrorIs(t, time.YearQuarterCollection{YearQuarters: []time.YearQuarter{start, start}}.Validate(), time.ErrInvalidYearQuarterCollection)
}

func Test_HourOfDayCollection(t *testing.T) {
	collection := time.MustNewHourOfDayCollection(nil)

	assert.NoError(t, collection.AddRange(time.HourOfDay{Hour: 22}, time.HourOfDay{Hour: 1}))
	assert.Equal(t, []time.HourOfDay{
		{Hour: 0}, {Hour: 1}, {Hour: 22}, {Hour: 23},
	}, collection.Hours)

	assert.NoError(t, collection.AddHour(time.HourOfDay{Hour: 22}))
	assert.Len(t, collection.Hours, 4)

	for _, hour := range collection.Hours {
		assert.False(t, collection.Before(hour))
		assert.False(t, collection.After(hour))
	}

	err := collection.AddHour(time.HourOfDay{Hour: 24})
	assert.Error(t, err)

	assert.ErrorIs(t, time.HourOfDayCollection{Hours: []time.HourOfDay{{Hour: 1}, {Hour: 1}}}.Validate(), time.ErrInvalidHourOfDayCollection)
}

func Test_HourOfDayCollection_JSON(t *testing.T) {
	collection := time.MustNewHourOfDayCollection([]time.HourOfDay{{Hour: 9}})

	data, err := json.Marshal(collection)
	assert.NoError(t, err)

	var decoded time.HourOfDayCollection
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, collection.Hours, decoded.Hours)
}
