package iso_639_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/stretchr/testify/assert"
)

func Test_New(t *testing.T) {
	tcs := []struct {
		name  string
		set3  string
		set2b string
		set2t string
		set1  string
		scope string
		typ   string
		nname string
		errs  []error
	}{
		{
			name: "all codes", set3: "deu", set2b: "ger", set2t: "deu", set1: "de",
			scope: "Individual", typ: "Living", nname: "German",
		},
		{
			name: "no set 2 or set 1 codes", set3: "aaa",
			scope: "Individual", typ: "Living", nname: "Ghotuo",
		},
		{
			name: "set 1 without set 2", set3: "hbs", set1: "sh",
			scope: "Macrolanguage", typ: "Living", nname: "Serbo-Croatian",
		},
		{
			name: "special code", set3: "und", set2b: "und", set2t: "und",
			scope: "Special", typ: "Special", nname: "Undetermined",
		},
		{
			name: "extinct", set3: "akk", set2b: "akk", set2t: "akk",
			scope: "Individual", typ: "Extinct", nname: "Akkadian",
		},
		{
			name: "codes are lowercased", set3: "FRA", set2b: "FRE", set2t: "FRA", set1: "FR",
			scope: "Individual", typ: "Living", nname: "French",
		},
		{
			name: "set 3 not in the file", set3: "xxx",
			scope: "Individual", typ: "Living", nname: "Ghotuo",
			errs: []error{iso_639.ErrSet3Code},
		},
		{
			name: "set 3 too short", set3: "de",
			scope: "Individual", typ: "Living", nname: "German",
			errs: []error{iso_639.ErrSet3Code},
		},
		{
			name: "set 2 bibliographic bad", set3: "deu", set2b: "de",
			scope: "Individual", typ: "Living", nname: "German",
			errs: []error{iso_639.ErrSet2BibliographicCode},
		},
		{
			name: "set 2 terminology bad", set3: "deu", set2t: "deu1",
			scope: "Individual", typ: "Living", nname: "German",
			errs: []error{iso_639.ErrSet2TerminologyCode},
		},
		{
			name: "set 1 bad", set3: "deu", set1: "deu",
			scope: "Individual", typ: "Living", nname: "German",
			errs: []error{iso_639.ErrSet1Code},
		},
		{
			name: "scope bad", set3: "deu",
			scope: "Group", typ: "Living", nname: "German",
			errs: []error{iso_639.ErrScope},
		},
		{
			name: "type bad", set3: "deu",
			scope: "Individual", typ: "Dead", nname: "German",
			errs: []error{iso_639.ErrType},
		},
		{
			name: "name empty", set3: "deu",
			scope: "Individual", typ: "Living", nname: "",
			errs: []error{iso_639.ErrName},
		},
		{
			name: "name too long", set3: "deu",
			scope: "Individual", typ: "Living", nname: strings.Repeat("a", 151),
			errs: []error{iso_639.ErrName},
		},
		{
			name: "reports every failure", set3: "de", set2b: "de", set1: "d",
			scope: "", typ: "", nname: "",
			errs: []error{iso_639.ErrSet3Code, iso_639.ErrSet2BibliographicCode, iso_639.ErrSet1Code, iso_639.ErrScope, iso_639.ErrType, iso_639.ErrName},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := iso_639.NewISO639(tc.set3, tc.set2b, tc.set2t, tc.set1, tc.scope, tc.typ, tc.nname)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, iso_639.ErrInvalidISO639)

				for _, expected := range tc.errs {
					assert.ErrorIs(tt, err, expected)
				}

				assert.Equal(tt, iso_639.ISO639{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, strings.ToLower(tc.set3), actual.Set3Code)
			assert.Equal(tt, tc.nname, actual.Name)
		})
	}
}

func Test_MustNew_panics(t *testing.T) {
	assert.Panics(t, func() {
		iso_639.MustNewISO639("xxx", "", "", "", "Individual", "Living", "Ghotuo")
	})
}

func Test_Validate_bad_id(t *testing.T) {
	err := iso_639.ISO639{Id: id.ID{1}, Set3Code: "deu", Scope: "Individual", Type: "Living", Name: "German"}.Validate()

	assert.ErrorIs(t, err, iso_639.ErrInvalidISO639)
	assert.ErrorIs(t, err, iso_639.ErrId)
	assert.ErrorIs(t, err, id.ErrInvalid)
}

func Test_JSON(t *testing.T) {
	language := iso_639.MustNewISO639("deu", "ger", "deu", "de", "Individual", "Living", "German")

	data, err := json.Marshal(language)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id":"`+language.Id.String()+`",
		"set-3-code":"deu",
		"set-2-bibliographic-code":"ger",
		"set-2-terminology-code":"deu",
		"set-1-code":"de",
		"scope":"Individual",
		"type":"Living",
		"name":"German"
	}`, string(data))

	var actual iso_639.ISO639
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, language, actual)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, language, actual, "unchanged on null")

	err = json.Unmarshal([]byte(`{"set-3-code":"deu","scope":"Individual","type":"Living","name":""}`), &actual)
	assert.ErrorIs(t, err, iso_639.ErrName)
	assert.Equal(t, language, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`{"set-3-code":"AAA","scope":"Individual","type":"Living","name":"Ghotuo"}`), &actual))
	assert.Equal(t, "aaa", actual.Set3Code, "the codes are lowercased")
	assert.False(t, actual.Set2BibliographicCode.Defined())
	assert.False(t, actual.Set1Code.Defined())
}

func Test_MarshalJSON_omits_absent_codes(t *testing.T) {
	language := iso_639.MustNewISO639("aaa", "", "", "", "Individual", "Living", "Ghotuo")

	data, err := json.Marshal(language)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "set-2-bibliographic-code")
	assert.NotContains(t, string(data), "set-2-terminology-code")
	assert.NotContains(t, string(data), "set-1-code")
}
