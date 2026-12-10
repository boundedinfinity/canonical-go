package onsethnicgroup2021_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/uk/ons-ethnic-group-2021"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rawId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	irishCode      = 14
	irishName      = "White: Irish"
	whiteGroupCode = 4
	whiteGroupName = "White"
)

func validGroup() onsethnicgroup2021.ONSEthnicGroup2021 {
	return onsethnicgroup2021.ONSEthnicGroup2021{
		Id:        id.MustParse(rawId),
		Code:      irishCode,
		Name:      irishName,
		GroupCode: whiteGroupCode,
		GroupName: whiteGroupName,
	}
}

func Test_ONSEthnicGroup2021_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input onsethnicgroup2021.ONSEthnicGroup2021
		errs  []error
	}{
		{name: "white irish", input: validGroup()},
		{name: "another group", input: onsethnicgroup2021.ONSEthnicGroup2021s[0]},
		{name: "nil id is valid", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Id = id.Zero()
			return g
		}()},
		{name: "code zero", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Code = 0
			return g
		}(), errs: []error{onsethnicgroup2021.ErrCode}},
		{name: "code too high", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Code = 20
			return g
		}(), errs: []error{onsethnicgroup2021.ErrCode}},
		{name: "empty name", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Name = ""
			return g
		}(), errs: []error{onsethnicgroup2021.ErrName}},
		{name: "name too long", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Name = strings.Repeat("a", 101)
			return g
		}(), errs: []error{onsethnicgroup2021.ErrName}},
		{name: "name differs from the file", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Name = "White: British"
			return g
		}(), errs: []error{onsethnicgroup2021.ErrName}},
		{name: "group code zero", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.GroupCode = 0
			return g
		}(), errs: []error{onsethnicgroup2021.ErrGroupCode}},
		{name: "group code too high", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.GroupCode = 6
			return g
		}(), errs: []error{onsethnicgroup2021.ErrGroupCode}},
		{name: "group code differs from the file", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.GroupCode = 5
			return g
		}(), errs: []error{onsethnicgroup2021.ErrGroupCode}},
		{name: "unknown group name", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.GroupName = "Martian"
			return g
		}(), errs: []error{onsethnicgroup2021.ErrGroupName}},
		{name: "group name differs from the file", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.GroupName = "Other ethnic group"
			return g
		}(), errs: []error{onsethnicgroup2021.ErrGroupName}},
		{name: "bad id", input: func() onsethnicgroup2021.ONSEthnicGroup2021 {
			g := validGroup()
			g.Id = id.ID([16]byte{1})
			return g
		}(), errs: []error{onsethnicgroup2021.ErrId}},
		{name: "reports every failure", input: onsethnicgroup2021.ONSEthnicGroup2021{}, errs: []error{onsethnicgroup2021.ErrCode, onsethnicgroup2021.ErrName, onsethnicgroup2021.ErrGroupCode, onsethnicgroup2021.ErrGroupName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, onsethnicgroup2021.ErrInvalidONSEthnicGroup2021)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewONSEthnicGroup2021(t *testing.T) {
	actual, err := onsethnicgroup2021.NewONSEthnicGroup2021(irishCode, irishName, whiteGroupCode, whiteGroupName)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, irishName, actual.Name)

	invalid, err := onsethnicgroup2021.NewONSEthnicGroup2021(irishCode, "White: British", whiteGroupCode, whiteGroupName)
	assert.ErrorIs(t, err, onsethnicgroup2021.ErrName)
	assert.Equal(t, onsethnicgroup2021.ONSEthnicGroup2021{}, invalid)

	assert.Panics(t, func() {
		onsethnicgroup2021.MustNewONSEthnicGroup2021(0, "", 0, "")
	})
}

func Test_ONSEthnicGroup2021_JSON(t *testing.T) {
	input := validGroup()
	expected := `{"id":"` + rawId + `","code":14,"name":"White: Irish","group-code":4,"group-name":"White"}`

	data, err := json.Marshal(input)
	require.NoError(t, err)
	assert.JSONEq(t, expected, string(data))

	var actual onsethnicgroup2021.ONSEthnicGroup2021
	require.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, input, actual)
}

func Test_ONSEthnicGroup2021_UnmarshalJSON_invalid(t *testing.T) {
	tcs := []struct {
		name        string
		input       string
		err         error
		wrapsEntity bool
	}{
		{name: "code zero", input: `{"code":0,"name":"White: Irish","group-code":4,"group-name":"White"}`, err: onsethnicgroup2021.ErrCode, wrapsEntity: true},
		{name: "name differs from the file", input: `{"code":14,"name":"White: British","group-code":4,"group-name":"White"}`, err: onsethnicgroup2021.ErrName, wrapsEntity: true},
		{name: "group code differs from the file", input: `{"code":14,"name":"White: Irish","group-code":5,"group-name":"White"}`, err: onsethnicgroup2021.ErrGroupCode, wrapsEntity: true},
		{name: "unknown group name", input: `{"code":14,"name":"White: Irish","group-code":4,"group-name":"Martian"}`, err: onsethnicgroup2021.ErrGroupName, wrapsEntity: true},
		{name: "bad id", input: `{"id":"nope","code":14,"name":"White: Irish","group-code":4,"group-name":"White"}`, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			start := validGroup()
			actual := start

			err := json.Unmarshal([]byte(tc.input), &actual)
			assert.ErrorIs(tt, err, tc.err)

			if tc.wrapsEntity {
				assert.ErrorIs(tt, err, onsethnicgroup2021.ErrInvalidONSEthnicGroup2021)
			}

			assert.Equal(tt, start, actual, "the receiver is unchanged on error")
		})
	}
}

func Test_ONSEthnicGroup2021_UnmarshalJSON_null(t *testing.T) {
	start := validGroup()
	actual := start

	require.NoError(t, json.Unmarshal([]byte("null"), &actual))
	assert.Equal(t, start, actual)
}
