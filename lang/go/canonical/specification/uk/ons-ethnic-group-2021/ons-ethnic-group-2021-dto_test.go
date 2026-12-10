package onsethnicgroup2021_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	"github.com/stretchr/testify/assert"
)

func Test_ONSEthnicGroup2021Dto_Validate(t *testing.T) {
	valid := onsethnicgroup2021.ONSEthnicGroup2021Dto(validGroup())

	assert.NoError(t, valid.Validate())

	invalid := valid
	invalid.GroupCode = 5
	assert.ErrorIs(t, invalid.Validate(), onsethnicgroup2021.ErrGroupCode)
	assert.ErrorIs(t, invalid.Validate(), onsethnicgroup2021.ErrInvalidONSEthnicGroup2021)
}

func Test_ONSEthnicGroup2021Dto_ToModel(t *testing.T) {
	dto := onsethnicgroup2021.ONSEthnicGroup2021Dto(validGroup())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, validGroup(), actual)

	dto.Name = "White: British"
	invalid, err := dto.ToModel()
	assert.ErrorIs(t, err, onsethnicgroup2021.ErrInvalidONSEthnicGroup2021)
	assert.Equal(t, onsethnicgroup2021.ONSEthnicGroup2021{}, invalid)
}

func Test_ONSEthnicGroup2021_ToDto(t *testing.T) {
	assert.Equal(t, onsethnicgroup2021.ONSEthnicGroup2021Dto(validGroup()), validGroup().ToDto())
}

func Test_ONSEthnicGroup2021Dto_JSON(t *testing.T) {
	input := onsethnicgroup2021.ONSEthnicGroup2021Dto(validGroup())
	expected := `{"id":"` + rawId + `","code":14,"name":"White: Irish","group-code":4,"group-name":"White"}`

	data, err := json.Marshal(input)
	assert.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual onsethnicgroup2021.ONSEthnicGroup2021Dto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_ONSEthnicGroup2021Dto_UnmarshalJSON_invalid(t *testing.T) {
	start := onsethnicgroup2021.ONSEthnicGroup2021Dto(validGroup())
	actual := start

	err := json.Unmarshal([]byte(`{"code":14,"name":"White: Irish","group-code":5,"group-name":"White"}`), &actual)
	assert.ErrorIs(t, err, onsethnicgroup2021.ErrGroupCode)
	assert.Equal(t, start, actual)
}
