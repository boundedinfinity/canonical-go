package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/stretchr/testify/assert"
)

func Test_YearQuarterCollectionDto_round_trip(t *testing.T) {
	model := time.MustNewYearQuarterCollection(yq("2026-Q2"), yq("2027-Q1"))

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_YearQuarterCollectionDto_Validate(t *testing.T) {
	dto := time.MustNewYearQuarterCollection(yq("2026-Q2"), yq("2027-Q1")).ToDto()

	noId := dto
	noId.Id = id.Zero
	assert.ErrorIs(t, noId.Validate(), time.ErrId)

	_, err := noId.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterCollection)

	bad := dto
	bad.YearQuarters = append(append([]time.YearQuarter{}, bad.YearQuarters...), bad.YearQuarters[0])
	assert.ErrorIs(t, bad.Validate(), time.ErrDuplicateYearQuarter)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, time.ErrInvalidYearQuarterCollection)
}

func Test_YearQuarterCollectionDto_JSON(t *testing.T) {
	expected := time.MustNewYearQuarterCollection(yq("2026-Q2"), yq("2027-Q1")).ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)

	var actual time.YearQuarterCollectionDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	bad := expected
	bad.YearQuarters = append(append([]time.YearQuarter{}, bad.YearQuarters...), bad.YearQuarters[0])
	data, err = json.Marshal(bad)
	assert.NoError(t, err)
	assert.ErrorIs(t, json.Unmarshal(data, &actual), time.ErrDuplicateYearQuarter)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
