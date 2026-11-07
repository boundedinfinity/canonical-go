package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_DayOfWeekCollectionDto_round_trip(t *testing.T) {
	model := time.MustNewDayOfWeekCollection(time.Monday, time.Saturday)

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_DayOfWeekCollectionDto_Validate(t *testing.T) {
	dto := time.MustNewDayOfWeekCollection(time.Monday, time.Saturday).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidDayOfWeekCollection)

	bad := dto
	bad.Days = append(append([]time.DayOfWeek{}, bad.Days...), bad.Days[0])
	assert.ErrorIs(t, bad.Validate(), time.ErrDuplicateDay)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidDayOfWeekCollection)
}

func Test_DayOfWeekCollectionDto_JSON(t *testing.T) {
	expected := time.MustNewDayOfWeekCollection(time.Monday, time.Saturday).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.DayOfWeekCollectionDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.Days = append(append([]time.DayOfWeek{}, bad.Days...), bad.Days[0])
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrDuplicateDay)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
