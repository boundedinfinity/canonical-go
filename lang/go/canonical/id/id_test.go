package id_test

import (
	"encoding/json"
	"testing"
	"uuid"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/stretchr/testify/assert"
)

const (
	validV4 = "f47ac10b-58cc-4372-a567-0e02b2c3d479"
	nilUUID = "00000000-0000-0000-0000-000000000000"
)

func Test_Parse(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
		err      error
	}{
		// Examples from the spec.
		{name: "valid version 4", input: validV4, expected: validV4},
		{name: "nil uuid is valid", input: nilUUID, expected: nilUUID},
		{name: "no hyphens", input: "f47ac10b58cc4372a5670e02b2c3d479", err: id.ErrInvalid},
		{name: "version 1", input: "f47ac10b-58cc-1372-a567-0e02b2c3d479", err: id.ErrInvalid},
		{name: "not a uuid", input: "not-a-uuid", err: id.ErrInvalid},

		// Implementation hint: uppercase is lowercased before validating.
		{name: "uppercase is lowercased", input: "F47AC10B-58CC-4372-A567-0E02B2C3D479", expected: validV4},
		{name: "mixed case is lowercased", input: "F47ac10b-58CC-4372-a567-0E02b2c3d479", expected: validV4},

		// Other rule edges.
		{name: "empty", input: "", err: id.ErrInvalid},
		{name: "version 7", input: "f47ac10b-58cc-7372-a567-0e02b2c3d479", err: id.ErrInvalid},
		{name: "wrong variant", input: "f47ac10b-58cc-4372-c567-0e02b2c3d479", err: id.ErrInvalid},
		{name: "braces", input: "{" + validV4 + "}", err: id.ErrInvalid},
		{name: "urn prefix", input: "urn:uuid:" + validV4, err: id.ErrInvalid},
		{name: "surrounding whitespace", input: " " + validV4 + " ", err: id.ErrInvalid},
		{name: "too short", input: validV4[:35], err: id.ErrInvalid},
		{name: "too long", input: validV4 + "0", err: id.ErrInvalid},
		{name: "non-hex character", input: "g47ac10b-58cc-4372-a567-0e02b2c3d479", err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := id.Parse(tc.input)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				assert.True(tt, actual.IsZero())
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual.String())
			assert.NoError(tt, actual.Validate())
		})
	}
}

func Test_MustParse(t *testing.T) {
	assert.Equal(t, validV4, id.MustParse(validV4).String())
	assert.Panics(t, func() { id.MustParse("not-a-uuid") })
}

func Test_Random(t *testing.T) {
	a, b := id.Random(), id.Random()

	assert.False(t, a.IsZero())
	assert.NotEqual(t, a, b)
	assert.NoError(t, a.Validate())
	assert.Equal(t, byte('4'), a.String()[14], "version nibble")
}

func Test_Zero(t *testing.T) {
	z := id.Zero()

	assert.True(t, z.IsZero())
	assert.Equal(t, id.ID{}, z)
	assert.Equal(t, nilUUID, z.String())
	assert.NoError(t, z.Validate())
}

func Test_IsZero(t *testing.T) {
	assert.True(t, id.ID{}.IsZero())
	assert.True(t, id.MustParse(nilUUID).IsZero())
	assert.False(t, id.MustParse(validV4).IsZero())
}

func Test_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input id.ID
		err   error
	}{
		{name: "version 4", input: id.MustParse(validV4)},
		{name: "random", input: id.Random()},
		{name: "nil uuid", input: id.Zero()},
		{name: "version 1", input: id.ID(uuid.MustParse("f47ac10b-58cc-1372-a567-0e02b2c3d479")), err: id.ErrInvalid},
		{name: "wrong variant", input: id.ID(uuid.MustParse("f47ac10b-58cc-4372-c567-0e02b2c3d479")), err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Text(t *testing.T) {
	expected := id.MustParse(validV4)

	data, err := expected.MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, validV4, string(data))

	var actual id.ID
	assert.NoError(t, actual.UnmarshalText(data))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, actual.UnmarshalText([]byte("nope")), id.ErrInvalid)
	assert.Equal(t, expected, actual, "unchanged on error")
}

func Test_Text_MapKey(t *testing.T) {
	expected := map[id.ID]int{id.MustParse(validV4): 1}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"`+validV4+`":1}`, string(data))

	var actual map[id.ID]int
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)
}

func Test_JSON(t *testing.T) {
	type wrapper struct {
		Id id.ID `json:"id"`
	}

	tcs := []struct {
		name  string
		input wrapper
		json  string
	}{
		{name: "version 4", input: wrapper{Id: id.MustParse(validV4)}, json: `{"id":"` + validV4 + `"}`},
		{name: "nil uuid", input: wrapper{Id: id.Zero()}, json: `{"id":"` + nilUUID + `"}`},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.json, string(data))

			var actual wrapper
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_UnmarshalJSON(t *testing.T) {
	valid := id.MustParse(validV4)

	tcs := []struct {
		name     string
		input    string
		start    id.ID
		expected id.ID
		err      error
	}{
		{name: "string", input: `"` + validV4 + `"`, expected: valid},
		{name: "uppercase string", input: `"F47AC10B-58CC-4372-A567-0E02B2C3D479"`, expected: valid},
		{name: "nil uuid string", input: `"` + nilUUID + `"`, start: valid, expected: id.Zero()},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid},
		{name: "invalid uuid string", input: `"nope"`, start: valid, expected: valid, err: id.ErrInvalid},
		{name: "version 1 string", input: `"f47ac10b-58cc-1372-a567-0e02b2c3d479"`, start: valid, expected: valid, err: id.ErrInvalid},
		{name: "empty string", input: `""`, start: valid, expected: valid, err: id.ErrInvalid},
		{name: "number", input: `123`, start: valid, expected: valid, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.start
			err := actual.UnmarshalJSON([]byte(tc.input))

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			} else {
				assert.NoError(tt, err)
			}

			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_MarshalJSON(t *testing.T) {
	data, err := json.Marshal(id.MustParse("F47AC10B-58CC-4372-A567-0E02B2C3D479"))

	assert.NoError(t, err)
	assert.Equal(t, `"`+validV4+`"`, string(data))
}
