package affix_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/stretchr/testify/assert"
)

func Test_SuffixCategoryDto(t *testing.T) {
	model := affix.MustNewSuffixCategory("Generational", "Family relationships.")
	dto := model.ToDto()

	assert.Equal(t, affix.SuffixCategoryDto{Id: model.Id, Name: model.Name, Description: model.Description}, dto)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	invalid, err := affix.SuffixCategoryDto{}.ToModel()
	assert.ErrorIs(t, err, affix.ErrInvalidSuffixCategory)
	assert.ErrorIs(t, err, affix.ErrName)
	assert.Equal(t, affix.SuffixCategory{}, invalid)
}

func Test_SuffixCategoryDto_JSON(t *testing.T) {
	dto := affix.MustNewSuffixCategory("Generational", "Family relationships.").ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)

	var actual affix.SuffixCategoryDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":""}`), &actual), affix.ErrName)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
