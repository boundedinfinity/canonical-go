package hl7_language_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	tcs := []struct {
		name  string
		code  string
		nname string
		errs  []error
	}{
		{name: "two letter code", code: "de", nname: "German"},
		{name: "three letter code", code: "ace", nname: "Achinese"},
		{name: "names with a semicolon list", code: "ady", nname: "Adyghe; Adygei"},
		{name: "upper case is lowercased", code: "DE", nname: "German"},
		{name: "name empty", code: "de", nname: "", errs: []error{hl7_language.ErrName}},
		{name: "name too long", code: "de", nname: strings.Repeat("a", 101), errs: []error{hl7_language.ErrName}},
		{name: "name does not match the file", code: "de", nname: "Dutch", errs: []error{hl7_language.ErrName}},
		{name: "code not in the file", code: "zz", nname: "German", errs: []error{hl7_language.ErrCode}},
		{name: "code too long", code: "deut", nname: "German", errs: []error{hl7_language.ErrCode}},
		{name: "code with a region", code: "en-US", nname: "English", errs: []error{hl7_language.ErrCode}},
		{name: "code empty", code: "", nname: "German", errs: []error{hl7_language.ErrCode}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := hl7_language.NewHL7Language(tc.code, tc.nname)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, hl7_language.ErrInvalidHL7Language)

				for _, expected := range tc.errs {
					assert.ErrorIs(tt, err, expected)
				}

				assert.Equal(tt, hl7_language.HL7Language{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, strings.ToLower(tc.code), actual.Code)
			assert.Equal(tt, tc.nname, actual.Name)
		})
	}
}

func Test_MustNew_panics(t *testing.T) {
	assert.Panics(t, func() {
		hl7_language.MustNewHL7Language("de", "Dutch")
	})
}

func Test_Validate_bad_id(t *testing.T) {
	err := hl7_language.HL7Language{Id: id.ID{1}, Code: "de", Name: "German"}.Validate()

	assert.ErrorIs(t, err, hl7_language.ErrInvalidHL7Language)
	assert.ErrorIs(t, err, hl7_language.ErrId)
	assert.ErrorIs(t, err, id.ErrInvalid)
}

func Test_Validate_accepts_upper_case_stored_code(t *testing.T) {
	language := hl7_language.HL7Language{Id: id.Random(), Code: "DE", Name: "German"}

	assert.NoError(t, language.Validate())
}

func Test_JSON(t *testing.T) {
	language := hl7_language.MustNewHL7Language("de", "German")

	data, err := json.Marshal(language)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+language.Id.String()+`","code":"de","name":"German"}`, string(data))

	var actual hl7_language.HL7Language
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, language, actual)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, language, actual, "unchanged on null")

	err = json.Unmarshal([]byte(`{"code":"de","name":"Dutch"}`), &actual)
	assert.ErrorIs(t, err, hl7_language.ErrName)
	assert.Equal(t, language, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`{"code":"DE","name":"German"}`), &actual))
	assert.Equal(t, "de", actual.Code, "the code is lowercased")
}
