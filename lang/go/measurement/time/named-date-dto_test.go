package time_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_NamedDateDto_round_trip(t *testing.T) {
	expected := time.MustNewNamedDate("Date of Birth", "DOB", time.MustParseDate("2026-11-07"))

	dto := expected.ToDto()
	assert.Equal(t, expected.Id, dto.Id)
	assert.Equal(t, expected.Name, dto.Name)
	assert.Equal(t, expected.Abbreviation, dto.Abbreviation)
	assert.Equal(t, expected.Date, dto.Date)

	actual, err := dto.ToModel()
	assert.NoError(t, err)
	assert.Equal(t, expected, actual)
}

func Test_NamedDateDto_Validate(t *testing.T) {
	date := time.MustParseDate("2026-11-07")

	tcs := []struct {
		name  string
		input time.NamedDateDto
		errs  []error
	}{
		{name: "valid", input: time.NamedDateDto{Id: namedDateId, Name: "n", Date: date}},
		{name: "zero id", input: time.NamedDateDto{Name: "n", Date: date}, errs: []error{time.ErrId}},
		{name: "empty name", input: time.NamedDateDto{Id: namedDateId, Date: date}, errs: []error{time.ErrName}},
		{name: "with abbreviation", input: time.NamedDateDto{Id: namedDateId, Name: "n", Abbreviation: optioner.Some("NN"), Date: date}},
		{name: "short abbreviation", input: time.NamedDateDto{Id: namedDateId, Name: "n", Abbreviation: optioner.Some("N"), Date: date}, errs: []error{time.ErrAbbreviation}},
		{name: "missing date", input: time.NamedDateDto{Id: namedDateId, Name: "n"}, errs: []error{time.ErrDate}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)

				_, err = tc.input.ToModel()
				assert.NoError(tt, err)
				return
			}

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}

			_, err = tc.input.ToModel()
			assert.ErrorIs(tt, err, time.ErrInvalidNamedDate)
		})
	}
}

func Test_NamedDateDto_JSON(t *testing.T) {
	expected := time.NamedDateDto{Id: namedDateId, Name: "Date of Birth", Abbreviation: optioner.Some("DOB"), Date: time.MustParseDate("2026-11-07")}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"Date of Birth","abbreviation":"DOB","date":"2026-11-07"}`, string(data))

	var actual time.NamedDateDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+id.New().String()+`","name":""}`), &actual), time.ErrName)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
