package hl7_administrative_gender_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/stretchr/testify/assert"
)

func Test_HL7AdministrativeGenderDto(t *testing.T) {
	model := hl7_administrative_gender.MustNewHL7AdministrativeGender("female", "Female", "Female.")
	dto := model.ToDto()

	assert.Equal(t, hl7_administrative_gender.HL7AdministrativeGenderDto{
		Id:          model.Id,
		Code:        model.Code,
		Name:        model.Name,
		Description: model.Description,
	}, dto)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	invalid, err := hl7_administrative_gender.HL7AdministrativeGenderDto{Name: "Female"}.ToModel()
	assert.ErrorIs(t, err, hl7_administrative_gender.ErrInvalidHL7AdministrativeGender)
	assert.ErrorIs(t, err, hl7_administrative_gender.ErrCode)
	assert.Equal(t, hl7_administrative_gender.HL7AdministrativeGender{}, invalid)
}

func Test_HL7AdministrativeGenderDto_JSON(t *testing.T) {
	dto := hl7_administrative_gender.MustNewHL7AdministrativeGender("female", "Female", "Female.").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var actual hl7_administrative_gender.HL7AdministrativeGenderDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Female"}`), &actual), hl7_administrative_gender.ErrCode)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
