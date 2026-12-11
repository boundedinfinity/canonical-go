package country_code_test

import (
	"encoding/json"
	country_code "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func Test_CountryCode_Validate(t *testing.T) {
	valid := func(fn func(*country_code.CountryCode)) country_code.CountryCode {
		c := country_code.CountryCode{Id: id.MustParse(testId), Code: "ENG", Name: "England"}
		fn(&c)
		return c
	}

	tcs := []struct {
		name  string
		input country_code.CountryCode
		errs  []error
	}{
		{name: "all fields", input: valid(func(*country_code.CountryCode) {})},
		{name: "name max counts runes", input: valid(func(c *country_code.CountryCode) { c.Name = strings.Repeat("é", 100) })},
		{name: "code lowercase", input: valid(func(c *country_code.CountryCode) { c.Code = "eng" }), errs: []error{country_code.ErrCode}},
		{name: "code too short", input: valid(func(c *country_code.CountryCode) { c.Code = "EN" }), errs: []error{country_code.ErrCode}},
		{name: "code too long", input: valid(func(c *country_code.CountryCode) { c.Code = "ENGL" }), errs: []error{country_code.ErrCode}},
		{name: "name empty", input: valid(func(c *country_code.CountryCode) { c.Name = "" }), errs: []error{country_code.ErrName}},
		{name: "name too long", input: valid(func(c *country_code.CountryCode) { c.Name = strings.Repeat("a", 101) }), errs: []error{country_code.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, country_code.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_CountryCode_JSON(t *testing.T) {
	actual := country_code.CountryCode{Id: id.MustParse(testId), Code: "ENG", Name: "England"}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+testId+`","code":"ENG","name":"England"}`, string(raw))

	var decoded country_code.CountryCode
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","code":"eng","name":"England"}`), &decoded), country_code.ErrCode)
}
