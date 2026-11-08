package name_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/stretchr/testify/assert"
)

func Test_Race_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "typical", input: "Black or African American"},
		{name: "shortest", input: "abc"},
		{name: "longest", input: strings.Repeat("a", 49)},
		{name: "multibyte counts runes", input: strings.Repeat("é", 49)},
		{name: "empty", input: "", err: name.ErrName},
		{name: "too short", input: "ab", err: name.ErrName},
		{name: "too long", input: strings.Repeat("a", 50), err: name.ErrName},
	}

	validId := id.New()

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := name.Race{Id: validId, Name: tc.input}.Validate()

			if tc.err == nil {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, name.ErrInvalidRace)
			assert.ErrorIs(tt, err, tc.err)
		})
	}
}

func Test_NewRace(t *testing.T) {
	actual, err := name.NewRace("Black or African American")
	assert.NoError(t, err)
	assert.Equal(t, "Black or African American", actual.Name)
	assert.False(t, actual.Id.IsZero(), "gets a new ID")

	_, err = name.NewRace("ab")
	assert.ErrorIs(t, err, name.ErrName)

	assert.Panics(t, func() { name.MustNewRace("") })
}

func Test_Race_JSON(t *testing.T) {
	expected := name.MustNewRace("Black or African American")

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+expected.Id.String()+`","name":"Black or African American"}`, string(data))

	var actual name.Race
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+expected.Id.String()+`","name":"ab"}`), &actual), name.ErrName)
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+expected.Id.String()+`"}`), &actual), name.ErrName, "missing name")
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"Black or African American"}`), &actual), name.ErrId, "missing id")
	assert.Equal(t, expected, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the value unchanged")
}

func Test_RaceDto(t *testing.T) {
	model := name.MustNewRace("Black or African American")
	dto := model.ToDto()

	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, model.Name, dto.Name)
	assert.NoError(t, dto.Validate())

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+model.Id.String()+`","name":"Black or African American"}`, string(data))

	var decoded name.RaceDto
	assert.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, dto, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+model.Id.String()+`","name":"ab"}`), &decoded), name.ErrName)
	assert.Equal(t, dto, decoded, "invalid JSON leaves the DTO unchanged")

	bad := name.RaceDto{Name: "ab"}
	assert.ErrorIs(t, bad.Validate(), name.ErrName)
	assert.ErrorIs(t, bad.Validate(), name.ErrId)

	_, err = bad.ToModel()
	assert.ErrorIs(t, err, name.ErrInvalidRace)
}
