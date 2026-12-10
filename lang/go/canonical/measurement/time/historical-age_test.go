package time_test

import (
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_HistoricalAge_Data(t *testing.T) {
	assert.NotEmpty(t, time.HistoricalAges)

	seen := map[string]bool{}

	for _, age := range time.HistoricalAges {
		assert.NoError(t, age.Validate(), age.Name)
		assert.False(t, age.Id.IsZero())

		key := age.Name
		assert.False(t, seen[key], key)
		seen[key] = true
	}
}

func Test_HistoricalAge_Get(t *testing.T) {
	age, err := time.GetHistoricalAge("bronze age")
	assert.NoError(t, err)
	assert.Equal(t, "Bronze Age", age.Name)

	_, err = time.GetHistoricalAge("Nope")
	assert.ErrorIs(t, err, time.ErrHistoricalAgeNotFound)
}

func Test_HistoricalAge_Find(t *testing.T) {
	assert.Len(t, time.FindHistoricalAges("Iron Age"), 1)

	matches := time.FindHistoricalAges("age")
	assert.Greater(t, len(matches), 1)

	assert.Empty(t, time.FindHistoricalAges("nope"))
}

func Test_HistoricalAge_During(t *testing.T) {
	ages := time.HistoricalAgesDuring(time.NewYear(0))

	names := map[string]bool{}
	for _, age := range ages {
		names[age.Name] = true
	}

	assert.True(t, names["Iron Age"])
	assert.True(t, names["Classical Antiquity"])
	assert.False(t, names["Middle Ages"])
}

func Test_HistoricalAge_Validate(t *testing.T) {
	age := time.MustNewHistoricalAge("Stone Age", time.MustParseYearRange("../-3000"))
	assert.NoError(t, age.Validate())

	_, err := time.NewHistoricalAge("", time.MustParseYearRange("../-3000"))
	assert.ErrorIs(t, err, time.ErrInvalidHistoricalAge)

	openRange := time.YearRange{}
	age = time.HistoricalAge{Id: testId, Name: "Stone Age", Range: openRange}
	assert.ErrorIs(t, age.Validate(), time.ErrInvalidHistoricalAge)

	long := time.HistoricalAge{Id: testId, Name: strings.Repeat("a", 101), Range: time.MustParseYearRange("../-3000")}
	assert.ErrorIs(t, long.Validate(), time.ErrInvalidHistoricalAge)
}

func Test_HistoricalAge_JSON(t *testing.T) {
	original := time.MustNewHistoricalAge("Stone Age", time.MustParseYearRange("../-3000"))

	dto := original.ToDto()
	assert.Equal(t, original.Name, dto.Name)

	model, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, original.Range.String(), model.Range.String())

	options := time.YearRange{Start: optioner.Some(time.NewYear(-3000))}
	_, err = time.NewHistoricalAge("Stone Age", options)
	assert.NoError(t, err)
}
