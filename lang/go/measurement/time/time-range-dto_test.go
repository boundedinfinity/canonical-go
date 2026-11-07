package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_TimeRangeDto_round_trip(t *testing.T) {
	model := time.MustNewTimeRange(time.MustParseTime("09:00:00Z"), time.MustParseTime("17:00:00Z"))

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_TimeRangeDto_Validate(t *testing.T) {
	dto := time.MustNewTimeRange(time.MustParseTime("09:00:00Z"), time.MustParseTime("17:00:00Z")).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidTimeRange)

	bad := dto
	bad.Start, bad.End = bad.End, bad.Start
	assert.ErrorIs(t, bad.Validate(), time.ErrOrder)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidTimeRange)
}

func Test_TimeRangeDto_JSON(t *testing.T) {
	expected := time.MustNewTimeRange(time.MustParseTime("09:00:00Z"), time.MustParseTime("17:00:00Z")).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.TimeRangeDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.Start, bad.End = bad.End, bad.Start
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrOrder)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
