package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_MonthRangeDto_round_trip(t *testing.T) {
	model := time.MustNewMonthRange(time.January, time.December)

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_MonthRangeDto_Validate(t *testing.T) {
	dto := time.MustNewMonthRange(time.January, time.December).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidMonthRange)

	bad := dto
	bad.Months = append(append([]time.Month{}, bad.Months...), bad.Months[0])
	assert.ErrorIs(t, bad.Validate(), time.ErrDuplicateMonth)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidMonthRange)
}

func Test_MonthRangeDto_JSON(t *testing.T) {
	expected := time.MustNewMonthRange(time.January, time.December).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.MonthRangeDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.Months = append(append([]time.Month{}, bad.Months...), bad.Months[0])
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrDuplicateMonth)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
