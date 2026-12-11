package iso_3166_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func us() iso_3166.ISO3166 {
	return iso_3166.ISO3166{Id: id.MustParse(testId), Alpha2Code: "US", Alpha3Code: "USA", NumericCode: "840", ShortName: "United States of America", Independent: true}
}

func Test_ISO3166_Validate(t *testing.T) {
	valid := func(fn func(*iso_3166.ISO3166)) iso_3166.ISO3166 {
		e := us()
		fn(&e)
		return e
	}

	tcs := []struct {
		name  string
		input iso_3166.ISO3166
		errs  []error
	}{
		{name: "required only", input: valid(func(*iso_3166.ISO3166) {})},
		{name: "full name", input: valid(func(e *iso_3166.ISO3166) { e.FullName = optioner.Some("the United States of America") })},
		{name: "short name max counts runes", input: valid(func(e *iso_3166.ISO3166) {
			e.ShortName = strings.Repeat("é", 100)
			e.Alpha2Code, e.Alpha3Code, e.NumericCode = "US", "USA", "840"
		})},
		{name: "alpha2 lowercase", input: valid(func(e *iso_3166.ISO3166) { e.Alpha2Code = "us" }), errs: []error{iso_3166.ErrAlpha2}},
		{name: "alpha2 not in data", input: valid(func(e *iso_3166.ISO3166) { e.Alpha2Code = "QQ" }), errs: []error{iso_3166.ErrAlpha2}},
		{name: "alpha3 not in data", input: valid(func(e *iso_3166.ISO3166) { e.Alpha3Code = "QQQ" }), errs: []error{iso_3166.ErrAlpha3}},
		{name: "numeric not in data", input: valid(func(e *iso_3166.ISO3166) { e.NumericCode = "999" }), errs: []error{iso_3166.ErrNumeric}},
		{name: "numeric leading zero kept", input: valid(func(e *iso_3166.ISO3166) {
			e.Alpha2Code, e.Alpha3Code, e.NumericCode = "AD", "AND", "020"
		})},
		{name: "short name empty", input: valid(func(e *iso_3166.ISO3166) { e.ShortName = "" }), errs: []error{iso_3166.ErrShortName}},
		{name: "full name empty", input: valid(func(e *iso_3166.ISO3166) { e.FullName = optioner.Some("") }), errs: []error{iso_3166.ErrFullName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, iso_3166.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_ISO3166_JSON_and_DTO(t *testing.T) {
	actual := us()

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+testId+`","alpha-2-code":"US","alpha-3-code":"USA","numeric-code":"840","short-name":"United States of America","independent":true}`, string(raw))

	var decoded iso_3166.ISO3166
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	model, err := actual.ToDto().ToModel()
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}

func Test_ISO3166_data(t *testing.T) {
	require.NotEmpty(t, iso_3166.ISO3166s)

	alpha2 := map[string]int{}
	alpha3 := map[string]int{}
	numeric := map[string]int{}

	for i, entry := range iso_3166.ISO3166s {
		assert.NoError(t, entry.Validate())

		if j, ok := alpha2[entry.Alpha2Code]; ok {
			t.Fatalf("alpha-2 %q repeats [%d]", entry.Alpha2Code, j)
		}
		alpha2[entry.Alpha2Code] = i

		if j, ok := alpha3[entry.Alpha3Code]; ok {
			t.Fatalf("alpha-3 %q repeats [%d]", entry.Alpha3Code, j)
		}
		alpha3[entry.Alpha3Code] = i

		if j, ok := numeric[entry.NumericCode]; ok {
			t.Fatalf("numeric %q repeats [%d]", entry.NumericCode, j)
		}
		numeric[entry.NumericCode] = i
	}

	found, ok := iso_3166.CountryCodes.Get("us")
	require.True(t, ok)
	assert.Equal(t, "US", found.Alpha2Code)

	resolved, err := iso_3166.CountryCodes.Resolve("US")
	assert.NoError(t, err)
	assert.Equal(t, "USA", resolved.Alpha3Code)

	_, err = iso_3166.CountryCodes.Resolve("QQ")
	assert.ErrorIs(t, err, iso_3166.ErrNotFound)
}
