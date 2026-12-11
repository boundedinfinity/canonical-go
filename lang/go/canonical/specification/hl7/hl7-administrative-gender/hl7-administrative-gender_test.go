package hl7_administrative_gender_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	tcs := []struct {
		name  string
		code  string
		nname string
		desc  string
		errs  []error
	}{
		{name: "male", code: "male", nname: "Male"},
		{name: "female", code: "female", nname: "Female"},
		{name: "other with description", code: "other", nname: "Other", desc: "Neither male nor female."},
		{name: "unknown", code: "unknown", nname: "Unknown"},
		{name: "description is trimmed", code: "male", nname: "Male", desc: "  Male.  "},
		{name: "name empty", code: "male", nname: "", errs: []error{hl7_administrative_gender.ErrName}},
		{name: "name too long", code: "male", nname: strings.Repeat("a", 51), errs: []error{hl7_administrative_gender.ErrName}},
		{name: "name does not match the file", code: "male", nname: "Female", errs: []error{hl7_administrative_gender.ErrName}},
		{name: "code not in the file", code: "MALE", nname: "Male", errs: []error{hl7_administrative_gender.ErrCode}},
		{name: "code empty", code: "", nname: "Male", errs: []error{hl7_administrative_gender.ErrCode}},
		{name: "description too long", code: "male", nname: "Male", desc: strings.Repeat("a", 251), errs: []error{hl7_administrative_gender.ErrDescription}},
		{
			name:  "reports every failure",
			code:  "nope",
			nname: "",
			desc:  strings.Repeat("a", 251),
			errs:  []error{hl7_administrative_gender.ErrCode, hl7_administrative_gender.ErrName, hl7_administrative_gender.ErrDescription},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := hl7_administrative_gender.NewHL7AdministrativeGender(tc.code, tc.nname, tc.desc)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, hl7_administrative_gender.ErrInvalidHL7AdministrativeGender)

				for _, expected := range tc.errs {
					assert.ErrorIs(tt, err, expected)
				}

				assert.Equal(tt, hl7_administrative_gender.HL7AdministrativeGender{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.code, actual.Code)
			assert.Equal(tt, tc.nname, actual.Name)
			assert.Equal(tt, optioner.OfZero(description.Description(strings.TrimSpace(tc.desc))), actual.Description)
		})
	}
}

func Test_MustNew_panics(t *testing.T) {
	assert.Panics(t, func() {
		hl7_administrative_gender.MustNewHL7AdministrativeGender("male", "Female", "")
	})
}

func Test_Validate_bad_id(t *testing.T) {
	err := hl7_administrative_gender.HL7AdministrativeGender{Id: id.ID{1}, Code: "male", Name: "Male"}.Validate()

	assert.ErrorIs(t, err, hl7_administrative_gender.ErrInvalidHL7AdministrativeGender)
	assert.ErrorIs(t, err, hl7_administrative_gender.ErrId)
	assert.ErrorIs(t, err, id.ErrInvalid)
}

func Test_JSON(t *testing.T) {
	gender := hl7_administrative_gender.MustNewHL7AdministrativeGender("female", "Female", "Female.")

	data, err := json.Marshal(gender)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+gender.Id.String()+`","code":"female","name":"Female","description":"Female."}`, string(data))

	var actual hl7_administrative_gender.HL7AdministrativeGender
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, gender, actual)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, gender, actual, "unchanged on null")

	err = json.Unmarshal([]byte(`{"code":"female","name":"Male"}`), &actual)
	assert.ErrorIs(t, err, hl7_administrative_gender.ErrName)
	assert.Equal(t, gender, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`{"code":"male","name":"Male"}`), &actual))
	assert.False(t, actual.Description.Defined(), "description is optional")
}

func Test_MarshalJSON_omits_absent_description(t *testing.T) {
	data, err := json.Marshal(hl7_administrative_gender.MustNewHL7AdministrativeGender("male", "Male", ""))
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "description")
}
