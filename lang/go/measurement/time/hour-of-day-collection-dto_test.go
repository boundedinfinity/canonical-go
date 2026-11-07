package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_HourOfDayCollectionDto_round_trip(t *testing.T) {
	model := time.MustNewHourOfDayCollection(9, 17)

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_HourOfDayCollectionDto_Validate(t *testing.T) {
	dto := time.MustNewHourOfDayCollection(9, 17).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidHourOfDayCollection)

	bad := dto
	bad.Hours = append(append([]time.HourOfDay{}, bad.Hours...), bad.Hours[0])
	assert.ErrorIs(t, bad.Validate(), time.ErrDuplicateHour)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidHourOfDayCollection)
}

func Test_HourOfDayCollectionDto_JSON(t *testing.T) {
	expected := time.MustNewHourOfDayCollection(9, 17).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.HourOfDayCollectionDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.Hours = append(append([]time.HourOfDay{}, bad.Hours...), bad.Hours[0])
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrDuplicateHour)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
