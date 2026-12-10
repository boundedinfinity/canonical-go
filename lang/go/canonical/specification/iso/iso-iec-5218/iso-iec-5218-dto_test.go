package isoiec5218_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/stretchr/testify/assert"
)

func Test_ISOIEC5218Dto(t *testing.T) {
	model := isoiec5218.MustNewISOIEC5218("2", "Female", "The person is female.")
	dto := model.ToDto()

	assert.Equal(t, isoiec5218.ISOIEC5218Dto{
		Id:          model.Id,
		Code:        model.Code,
		Name:        model.Name,
		Description: model.Description,
	}, dto)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	invalid, err := isoiec5218.ISOIEC5218Dto{Name: "Female"}.ToModel()
	assert.ErrorIs(t, err, isoiec5218.ErrInvalidISOIEC5218)
	assert.ErrorIs(t, err, isoiec5218.ErrCode)
	assert.Equal(t, isoiec5218.ISOIEC5218{}, invalid)
}

func Test_ISOIEC5218Dto_JSON(t *testing.T) {
	dto := isoiec5218.MustNewISOIEC5218("2", "Female", "The person is female.").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var actual isoiec5218.ISOIEC5218Dto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Female"}`), &actual), isoiec5218.ErrCode)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
