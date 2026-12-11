package cdc_race_and_ethnicity_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_CDCRaceAndEthnicityDto_Validate(t *testing.T) {
	valid := cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(child())

	assert.NoError(t, valid.Validate())

	invalid := valid
	invalid.ParentCode = optioner.Some(notHispanicCode)
	assert.ErrorIs(t, invalid.Validate(), cdc_race_and_ethnicity.ErrParentCode)
	assert.ErrorIs(t, invalid.Validate(), cdc_race_and_ethnicity.ErrInvalidCDCRaceAndEthnicity)
}

func Test_CDCRaceAndEthnicityDto_ToModel(t *testing.T) {
	dto := cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(child())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, child(), actual)

	dto.Code = "9999-9"
	invalid, err := dto.ToModel()
	assert.ErrorIs(t, err, cdc_race_and_ethnicity.ErrInvalidCDCRaceAndEthnicity)
	assert.Equal(t, cdc_race_and_ethnicity.CDCRaceAndEthnicity{}, invalid)
}

func Test_CDCRaceAndEthnicity_ToDto(t *testing.T) {
	assert.Equal(t, cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(child()), child().ToDto())
	assert.Equal(t, cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(topLevel()), topLevel().ToDto())
}

func Test_CDCRaceAndEthnicityDto_JSON(t *testing.T) {
	input := cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(topLevel())
	expected := `{"id":"` + rawId + `","code":"` + hispanicCode + `","name":"` + hispanicName + `"}`

	data, err := json.Marshal(input)
	assert.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual cdc_race_and_ethnicity.CDCRaceAndEthnicityDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_CDCRaceAndEthnicityDto_UnmarshalJSON_invalid(t *testing.T) {
	start := cdc_race_and_ethnicity.CDCRaceAndEthnicityDto(child())
	actual := start

	err := json.Unmarshal([]byte(`{"code":"2148-5","name":"Mexican"}`), &actual)
	assert.ErrorIs(t, err, cdc_race_and_ethnicity.ErrParentCode)
	assert.Equal(t, start, actual)
}
