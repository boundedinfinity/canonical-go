package omb_spd_15_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/omb/omb-spd-15"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rawId      = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"
	whiteName  = "White"
	whiteDef   = "Individuals with origins in any of the original peoples of Europe, including, for example, English, German, Irish, Italian, Polish, and Scottish."
	asianName  = "Asian"
	asianDef   = "Individuals with origins in any of the original peoples of Central or East Asia, Southeast Asia, or South Asia, including, for example, Chinese, Asian Indian, Filipino, Vietnamese, Korean, and Japanese."
	badIdValue = "not-an-id"
)

func validOMBSPD15() omb_spd_15.OMBSPD15 {
	return omb_spd_15.OMBSPD15{
		Id:         id.MustParse(rawId),
		Name:       whiteName,
		Definition: whiteDef,
	}
}

func Test_OMBSPD15_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input omb_spd_15.OMBSPD15
		errs  []error
	}{
		{name: "white", input: validOMBSPD15()},
		{name: "asian", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Name = asianName
			c.Definition = asianDef
			return c
		}()},
		{name: "nil id is valid", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Id = id.Zero()
			return c
		}()},
		{name: "longest data definition is valid", input: func() omb_spd_15.OMBSPD15 {
			// "White" has a fixed definition in the data, so only a data
			// entry can exercise the length rule. Use the longest entry.
			return omb_spd_15.OMBSPD15s[0]
		}()},
		{name: "unknown name", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Name = "Martian"
			return c
		}(), errs: []error{omb_spd_15.ErrName}},
		{name: "empty name", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Name = ""
			return c
		}(), errs: []error{omb_spd_15.ErrName}},
		{name: "empty definition", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Definition = ""
			return c
		}(), errs: []error{omb_spd_15.ErrDefinition}},
		{name: "definition too long", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Definition = strings.Repeat("a", 501)
			return c
		}(), errs: []error{omb_spd_15.ErrDefinition}},
		{name: "definition differs from the file", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Definition = "Something else."
			return c
		}(), errs: []error{omb_spd_15.ErrDefinition}},
		{name: "bad id", input: func() omb_spd_15.OMBSPD15 {
			c := validOMBSPD15()
			c.Id = id.ID([16]byte{1})
			return c
		}(), errs: []error{omb_spd_15.ErrId}},
		{name: "reports every failure", input: omb_spd_15.OMBSPD15{}, errs: []error{omb_spd_15.ErrName, omb_spd_15.ErrDefinition}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, omb_spd_15.ErrInvalidOMBSPD15)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewOMBSPD15(t *testing.T) {
	actual, err := omb_spd_15.NewOMBSPD15(whiteName, whiteDef)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, whiteName, actual.Name)
	assert.Equal(t, whiteDef, actual.Definition)

	invalid, err := omb_spd_15.NewOMBSPD15("Martian", "Something else.")
	assert.ErrorIs(t, err, omb_spd_15.ErrInvalidOMBSPD15)
	assert.Equal(t, omb_spd_15.OMBSPD15{}, invalid)

	assert.Panics(t, func() { omb_spd_15.MustNewOMBSPD15(whiteName, "Something else.") })
}

func Test_OMBSPD15_JSON(t *testing.T) {
	input := validOMBSPD15()
	expected := `{"id":"` + rawId + `","name":"` + whiteName + `","definition":` + mustQuote(t, whiteDef) + `}`

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual omb_spd_15.OMBSPD15
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_OMBSPD15_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		name        string
		input       string
		err         error
		wrapsEntity bool
	}{
		{name: "missing name", input: `{"definition":` + mustQuote(t, whiteDef) + `}`, err: omb_spd_15.ErrName, wrapsEntity: true},
		{name: "unknown name", input: `{"name":"Martian","definition":` + mustQuote(t, whiteDef) + `}`, err: omb_spd_15.ErrName, wrapsEntity: true},
		{name: "wrong definition", input: `{"name":"White","definition":"Something else."}`, err: omb_spd_15.ErrDefinition, wrapsEntity: true},
		{name: "bad id", input: `{"id":"` + badIdValue + `","name":"White","definition":` + mustQuote(t, whiteDef) + `}`, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			start := validOMBSPD15()
			actual := start

			err := json.Unmarshal([]byte(tc.input), &actual)
			assert.ErrorIs(tt, err, tc.err)

			if tc.wrapsEntity {
				assert.ErrorIs(tt, err, omb_spd_15.ErrInvalidOMBSPD15)
			}

			assert.Equal(tt, start, actual, "the receiver is unchanged on error")
		})
	}
}

func Test_OMBSPD15_UnmarshalJSON_null(t *testing.T) {
	start := validOMBSPD15()
	actual := start

	require.NoError(t, json.Unmarshal([]byte("null"), &actual))
	assert.Equal(t, start, actual)
}

func mustQuote(t *testing.T, s string) string {
	t.Helper()

	data, err := json.Marshal(s)
	require.NoError(t, err)

	return string(data)
}
