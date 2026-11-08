package name_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/stretchr/testify/assert"
)

func Test_NameFormatterDto_round_trip(t *testing.T) {
	model := name.MustNewNameFormatter("Western", "First, middle, last.", westernPattern)
	dto := model.ToDto()

	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, model.Name, dto.Name)
	assert.Equal(t, model.Description, dto.Description)
	assert.Equal(t, model.Pattern, dto.Pattern)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)
}

func Test_NameFormatterDto_ToModel_invalid(t *testing.T) {
	dto := name.NameFormatterDto{Id: id.New(), Name: "Western", Pattern: "{given}"}

	actual, err := dto.ToModel()

	assert.ErrorIs(t, err, name.ErrInvalidNameFormatter)
	assert.ErrorIs(t, err, name.ErrPattern)
	assert.Equal(t, name.NameFormatter{}, actual)
	assert.ErrorIs(t, dto.Validate(), name.ErrPattern)
}

func Test_NameFormatterDto_JSON(t *testing.T) {
	dto := name.MustNewNameFormatter("Western", "", westernPattern).ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+dto.Id.String()+`","name":"Western","pattern":"`+westernPattern+`"}`, string(data))

	var actual name.NameFormatterDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	var invalid name.NameFormatterDto
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Western","pattern":"{first}"}`), &invalid), name.ErrId)
	assert.Equal(t, name.NameFormatterDto{}, invalid)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
