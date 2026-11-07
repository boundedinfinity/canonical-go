package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_YearQuarterRangeDto_round_trip(t *testing.T) {
	model := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1"))

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_YearQuarterRangeDto_Validate(t *testing.T) {
	dto := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1")).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterRange)

	bad := dto
	bad.Start, bad.End = bad.End, bad.Start
	assert.ErrorIs(t, bad.Validate(), time.ErrOrder)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterRange)
}

func Test_YearQuarterRangeDto_JSON(t *testing.T) {
	expected := time.MustNewYearQuarterRange(yq("2026-Q2"), yq("2028-Q1")).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.YearQuarterRangeDto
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
