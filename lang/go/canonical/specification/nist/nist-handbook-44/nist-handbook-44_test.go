package nist_handbook_44_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	nist_handbook_44 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/nist/nist-handbook-44"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func ptr[T any](v T) *T {
	return &v
}

// pound is the valid "avoirdupois pound" entry of the data set.
func pound() nist_handbook_44.NISTHandbook44 {
	return nist_handbook_44.MustNewNISTHandbook44("avoirdupois pound", nil, []string{"lb"}, "mass", "avoirdupois", ptr(0.45359237), "")
}

func Test_NewNISTHandbook44(t *testing.T) {
	tcs := []struct {
		label         string
		name          string
		aliases       []string
		abbreviations []string
		quantity      string
		system        string
		siValue       *float64
		siRatio       string
		errs          []error
	}{
		{
			label: "si value", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237),
		},
		{
			label: "si ratio", name: "U.S. survey foot",
			quantity: "length", system: "us-survey", siRatio: "1200/3937",
		},
		{
			label: "aliases", name: "rod", aliases: []string{"pole", "perch"}, abbreviations: []string{"rd"},
			quantity: "length", system: "us-customary", siValue: ptr(5.0292),
		},
		{label: "name empty", quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrName}},
		{
			label: "name too long", name: strings.Repeat("a", 51),
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrName},
		},
		{
			label: "name not in data set", name: "stone",
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrName},
		},
		{
			label: "alias too long", name: "avoirdupois pound", aliases: []string{strings.Repeat("a", 51)},
			abbreviations: []string{"lb"}, quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{nist_handbook_44.ErrAliases},
		},
		{
			label: "aliases do not match", name: "avoirdupois pound", aliases: []string{"pound"},
			abbreviations: []string{"lb"}, quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237),
			errs: []error{nist_handbook_44.ErrAliases},
		},
		{
			label: "abbreviation too long", name: "avoirdupois pound", abbreviations: []string{strings.Repeat("a", 11)},
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrAbbreviations},
		},
		{
			label: "abbreviations do not match", name: "avoirdupois pound", abbreviations: []string{"lbs"},
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrAbbreviations},
		},
		{
			label: "quantity not one of", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "time", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrQuantity},
		},
		{
			label: "quantity does not match", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "length", system: "avoirdupois", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrQuantity},
		},
		{
			label: "system not one of", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "imperial", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrSystem},
		},
		{
			label: "system does not match", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "troy", siValue: ptr(0.45359237), errs: []error{nist_handbook_44.ErrSystem},
		},
		{
			label: "si value negative", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "avoirdupois", siValue: ptr(-1.0), errs: []error{nist_handbook_44.ErrSIValue},
		},
		{
			label: "si ratio malformed", name: "U.S. survey foot",
			quantity: "length", system: "us-survey", siRatio: "1200/0", errs: []error{nist_handbook_44.ErrSIRatio},
		},
		{
			label: "both si equivalents", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "avoirdupois", siValue: ptr(0.45359237), siRatio: "1200/3937",
			errs: []error{nist_handbook_44.ErrSIRatio, nist_handbook_44.ErrSIEquivalent},
		},
		{
			label: "neither si equivalent", name: "avoirdupois pound", abbreviations: []string{"lb"},
			quantity: "mass", system: "avoirdupois", errs: []error{nist_handbook_44.ErrSIValue, nist_handbook_44.ErrSIEquivalent},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			actual, err := nist_handbook_44.NewNISTHandbook44(tc.name, tc.aliases, tc.abbreviations, tc.quantity, tc.system, tc.siValue, tc.siRatio)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, nist_handbook_44.ErrInvalidNISTHandbook44)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, nist_handbook_44.NISTHandbook44{}, actual)
				return
			}

			require.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.name, actual.Name)
			assert.Equal(tt, optioner.OfSlice(tc.aliases), actual.Aliases)
			assert.Equal(tt, optioner.OfSlice(tc.abbreviations), actual.Abbreviations)
			assert.Equal(tt, tc.quantity, actual.Quantity)
			assert.Equal(tt, tc.system, actual.System)
			assert.Equal(tt, optioner.OfPtr(tc.siValue), actual.SIValue)
			assert.Equal(tt, optioner.OfZero(tc.siRatio), actual.SIRatio)
		})
	}
}

func Test_NISTHandbook44_empty_aliases_is_invalid(t *testing.T) {
	unit := pound()
	unit.Aliases = optioner.Some([]string{})

	err := unit.Validate()
	assert.ErrorIs(t, err, nist_handbook_44.ErrInvalidNISTHandbook44)
	assert.ErrorIs(t, err, nist_handbook_44.ErrAliases)
}

func Test_NISTHandbook44_JSON(t *testing.T) {
	input := nist_handbook_44.NISTHandbook44{
		Id:            id.Random(),
		Name:          "avoirdupois pound",
		Abbreviations: optioner.Some([]string{"lb"}),
		Quantity:      "mass",
		System:        "avoirdupois",
		SIValue:       optioner.Some(0.45359237),
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t,
		`{"id":"`+input.Id.String()+`","name":"avoirdupois pound","abbreviations":["lb"],`+
			`"quantity":"mass","system":"avoirdupois","si-value":0.45359237}`,
		string(data))

	var actual nist_handbook_44.NISTHandbook44
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_NISTHandbook44_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		label string
		input string
		errs  []error
	}{
		{
			label: "bad si ratio",
			input: `{"name":"U.S. survey foot","quantity":"length","system":"us-survey","si-ratio":"1234"}`,
			errs:  []error{nist_handbook_44.ErrSIRatio},
		},
		{
			label: "empty aliases",
			input: `{"name":"avoirdupois pound","aliases":[],"abbreviations":["lb"],"quantity":"mass","system":"avoirdupois","si-value":0.45359237}`,
			errs:  []error{nist_handbook_44.ErrAliases},
		},
		{
			label: "wrong abbreviation",
			input: `{"name":"avoirdupois pound","abbreviations":["lbs"],"quantity":"mass","system":"avoirdupois","si-value":0.45359237}`,
			errs:  []error{nist_handbook_44.ErrAbbreviations},
		},
		{
			label: "si value as string",
			input: `{"name":"avoirdupois pound","abbreviations":["lb"],"quantity":"mass","system":"avoirdupois","si-value":"0.45359237"}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.label, func(tt *testing.T) {
			var actual nist_handbook_44.NISTHandbook44
			err := json.Unmarshal([]byte(tc.input), &actual)

			if len(tc.errs) == 0 {
				assert.Error(tt, err)
				return
			}

			assert.ErrorIs(tt, err, nist_handbook_44.ErrInvalidNISTHandbook44)
			for _, e := range tc.errs {
				assert.ErrorIs(tt, err, e)
			}
			assert.Equal(tt, nist_handbook_44.NISTHandbook44{}, actual)
		})
	}
}

func Test_NISTHandbook44Dto(t *testing.T) {
	unit := pound()
	dto := unit.ToDto()

	assert.Equal(t, unit.Id, dto.Id)
	require.NoError(t, dto.Validate())

	model, err := dto.ToModel()
	require.NoError(t, err)
	assert.Equal(t, unit, model)

	bad := dto
	bad.SIValue = optioner.None[float64]()
	err = bad.Validate()
	assert.ErrorIs(t, err, nist_handbook_44.ErrSIEquivalent)
}

func Test_NISTHandbook44Dto_JSON(t *testing.T) {
	dto := pound().ToDto()

	data, err := json.Marshal(dto)
	require.NoError(t, err)

	var actual nist_handbook_44.NISTHandbook44Dto
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	var invalid nist_handbook_44.NISTHandbook44Dto
	assert.Error(t, json.Unmarshal([]byte(`{"name":"avoirdupois pound","quantity":"mass","system":"avoirdupois"}`), &invalid))
}
