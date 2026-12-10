package hl7language_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/stretchr/testify/assert"
)

func Test_HL7LanguageDto(t *testing.T) {
	model := hl7language.MustNewHL7Language("de", "German")
	dto := model.ToDto()

	assert.Equal(t, hl7language.HL7LanguageDto{Id: model.Id, Code: model.Code, Name: model.Name}, dto)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	invalid, err := hl7language.HL7LanguageDto{Name: "German"}.ToModel()
	assert.ErrorIs(t, err, hl7language.ErrInvalidHL7Language)
	assert.ErrorIs(t, err, hl7language.ErrCode)
	assert.Equal(t, hl7language.HL7Language{}, invalid)
}

func Test_HL7LanguageDto_JSON(t *testing.T) {
	dto := hl7language.MustNewHL7Language("de", "German").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var actual hl7language.HL7LanguageDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.NoError(t, json.Unmarshal([]byte(`{"code":"DE","name":"German"}`), &actual))
	assert.Equal(t, "de", actual.Code)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"German"}`), &actual), hl7language.ErrCode)
	assert.Equal(t, "de", actual.Code, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, "de", actual.Code)
}
