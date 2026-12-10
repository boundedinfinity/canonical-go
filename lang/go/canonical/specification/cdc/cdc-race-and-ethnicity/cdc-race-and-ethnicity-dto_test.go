package cdcraceandethnicity_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/cdc/cdc-race-and-ethnicity"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_CDCRaceAndEthnicityDto_Validate(t *testing.T) {
	valid := cdcraceandethnicity.CDCRaceAndEthnicityDto(child())

	assert.NoError(t, valid.Validate())

	invalid := valid
	invalid.ParentCode = optioner.Some(notHispanicCode)
	assert.ErrorIs(t, invalid.Validate(), cdcraceandethnicity.ErrParentCode)
	assert.ErrorIs(t, invalid.Validate(), cdcraceandethnicity.ErrInvalidCDCRaceAndEthnicity)
}

func Test_CDCRaceAndEthnicityDto_ToModel(t *testing.T) {
	dto := cdcraceandethnicity.CDCRaceAndEthnicityDto(child())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, child(), actual)

	dto.Code = "9999-9"
	invalid, err := dto.ToModel()
	assert.ErrorIs(t, err, cdcraceandethnicity.ErrInvalidCDCRaceAndEthnicity)
	assert.Equal(t, cdcraceandethnicity.CDCRaceAndEthnicity{}, invalid)
}

func Test_CDCRaceAndEthnicity_ToDto(t *testing.T) {
	assert.Equal(t, cdcraceandethnicity.CDCRaceAndEthnicityDto(child()), child().ToDto())
	assert.Equal(t, cdcraceandethnicity.CDCRaceAndEthnicityDto(topLevel()), topLevel().ToDto())
}

func Test_CDCRaceAndEthnicityDto_JSON(t *testing.T) {
	input := cdcraceandethnicity.CDCRaceAndEthnicityDto(topLevel())
	expected := `{"id":"` + rawId + `","code":"` + hispanicCode + `","name":"` + hispanicName + `"}`

	data, err := json.Marshal(input)
	assert.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual cdcraceandethnicity.CDCRaceAndEthnicityDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_CDCRaceAndEthnicityDto_UnmarshalJSON_invalid(t *testing.T) {
	start := cdcraceandethnicity.CDCRaceAndEthnicityDto(child())
	actual := start

	err := json.Unmarshal([]byte(`{"code":"2148-5","name":"Mexican"}`), &actual)
	assert.ErrorIs(t, err, cdcraceandethnicity.ErrParentCode)
	assert.Equal(t, start, actual)
}
