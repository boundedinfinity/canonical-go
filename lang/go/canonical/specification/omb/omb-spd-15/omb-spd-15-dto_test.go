package omb_spd_15_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_OMBSPD15Dto_Validate(t *testing.T) {
	valid := omb_spd_15.OMBSPD15Dto(validOMBSPD15())

	assert.NoError(t, valid.Validate())

	invalid := valid
	invalid.Definition = "Something else."
	assert.ErrorIs(t, invalid.Validate(), omb_spd_15.ErrDefinition)
	assert.ErrorIs(t, invalid.Validate(), omb_spd_15.ErrInvalidOMBSPD15)
}

func Test_OMBSPD15Dto_ToModel(t *testing.T) {
	dto := omb_spd_15.OMBSPD15Dto(validOMBSPD15())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, validOMBSPD15(), actual)

	dto.Definition = "Something else."
	invalid, err := dto.ToModel()
	assert.ErrorIs(t, err, omb_spd_15.ErrInvalidOMBSPD15)
	assert.Equal(t, omb_spd_15.OMBSPD15{}, invalid)
}

func Test_OMBSPD15_ToDto(t *testing.T) {
	model := validOMBSPD15()
	assert.Equal(t, omb_spd_15.OMBSPD15Dto(validOMBSPD15()), model.ToDto())
}

func Test_OMBSPD15Dto_JSON(t *testing.T) {
	input := omb_spd_15.OMBSPD15Dto(validOMBSPD15())
	expected := `{"id":"` + rawId + `","name":"White","definition":` + mustQuote(t, whiteDef) + `}`

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual omb_spd_15.OMBSPD15Dto
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_OMBSPD15Dto_UnmarshalJSON_invalid(t *testing.T) {
	start := omb_spd_15.OMBSPD15Dto(validOMBSPD15())
	actual := start

	err := json.Unmarshal([]byte(`{"name":"White","definition":"Something else."}`), &actual)
	assert.ErrorIs(t, err, omb_spd_15.ErrDefinition)
	assert.Equal(t, start, actual)
}
