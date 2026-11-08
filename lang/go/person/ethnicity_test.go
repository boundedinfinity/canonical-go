package person_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person"
	"github.com/stretchr/testify/assert"
)

func Test_Ethnicity_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "typical", input: "Hispanic or Latino"},
		{name: "shortest", input: "abc"},
		{name: "longest", input: strings.Repeat("a", 49)},
		{name: "multibyte counts runes", input: strings.Repeat("é", 49)},
		{name: "empty", input: "", err: person.ErrName},
		{name: "too short", input: "ab", err: person.ErrName},
		{name: "too long", input: strings.Repeat("a", 50), err: person.ErrName},
	}

	validId := id.New()

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := person.Ethnicity{Id: validId, Name: tc.input}.Validate()

			if tc.err == nil {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, person.ErrInvalidEthnicity)
			assert.ErrorIs(tt, err, tc.err)
		})
	}
}

func Test_NewEthnicity(t *testing.T) {
	actual, err := person.NewEthnicity("Hispanic or Latino")
	assert.NoError(t, err)
	assert.Equal(t, "Hispanic or Latino", actual.Name)
	assert.False(t, actual.Id.IsZero(), "gets a new ID")

	_, err = person.NewEthnicity("ab")
	assert.ErrorIs(t, err, person.ErrName)

	assert.Panics(t, func() { person.MustNewEthnicity("") })
}

func Test_Ethnicity_JSON(t *testing.T) {
	expected := person.MustNewEthnicity("Hispanic or Latino")

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+expected.Id.String()+`","name":"Hispanic or Latino"}`, string(data))

	var actual person.Ethnicity
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+expected.Id.String()+`","name":"ab"}`), &actual), person.ErrName)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+expected.Id.String()+`"}`), &actual), person.ErrName, "missing name")
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Hispanic or Latino"}`), &actual), person.ErrId, "missing id")
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")
}

func Test_EthnicityDto(t *testing.T) {
	model := person.MustNewEthnicity("Hispanic or Latino")
	dto := model.ToDto()

	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, model.Name, dto.Name)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+model.Id.String()+`","name":"Hispanic or Latino"}`, string(data))

	var decoded person.EthnicityDto
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, dto, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+model.Id.String()+`","name":"ab"}`), &decoded), person.ErrName)
	assert.Equal(t, dto, decoded, "invalid JSON leaves the DTO unchanged")

	bad := person.EthnicityDto{Name: "ab"}
	assert.ErrorIs(t, bad.Validate(), person.ErrName)
	assert.ErrorIs(t, bad.Validate(), person.ErrId)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, person.ErrInvalidEthnicity)
}
