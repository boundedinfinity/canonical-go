package affix_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/stretchr/testify/assert"
)

func Test_PrefixCategoryDto(t *testing.T) {
	model := affix.MustNewPrefixCategory("Common", "Everyday titles.")
	dto := model.ToDto()

	assert.Equal(t, affix.PrefixCategoryDto{Id: model.Id, Name: model.Name, Description: model.Description}, dto)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	invalid, err := affix.PrefixCategoryDto{}.ToModel()
	assert.ErrorIs(t, err, affix.ErrInvalidPrefixCategory)
	assert.ErrorIs(t, err, affix.ErrName)
	assert.Equal(t, affix.PrefixCategory{}, invalid)
}

func Test_PrefixCategoryDto_JSON(t *testing.T) {
	dto := affix.MustNewPrefixCategory("Common", "Everyday titles.").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var actual affix.PrefixCategoryDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":""}`), &actual), affix.ErrName)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
