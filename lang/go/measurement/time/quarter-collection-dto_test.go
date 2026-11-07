package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_QuarterCollectionDto_round_trip(t *testing.T) {
	model := time.MustNewQuarterCollection(time.Q1, time.Q3)

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_QuarterCollectionDto_Validate(t *testing.T) {
	dto := time.MustNewQuarterCollection(time.Q1, time.Q3).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidQuarterCollection)

	bad := dto
	bad.Quarters = append(append([]time.Quarter{}, bad.Quarters...), bad.Quarters[0])
	assert.ErrorIs(t, bad.Validate(), time.ErrDuplicateQuarter)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidQuarterCollection)
}

func Test_QuarterCollectionDto_JSON(t *testing.T) {
	expected := time.MustNewQuarterCollection(time.Q1, time.Q3).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.QuarterCollectionDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.Quarters = append(append([]time.Quarter{}, bad.Quarters...), bad.Quarters[0])
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrDuplicateQuarter)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
