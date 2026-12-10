package description_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/stretchr/testify/assert"
)

func Test_Parse(t *testing.T) {
	tcs := []struct {
		name     string
		input    string
		expected string
		err      error
	}{
		{name: "valid", input: "The description of the label.", expected: "The description of the label."},
		{name: "min length", input: "a", expected: "a"},
		{name: "max length", input: strings.Repeat("a", 250), expected: strings.Repeat("a", 250)},
		{name: "max counts runes", input: strings.Repeat("é", 250), expected: strings.Repeat("é", 250)},
		{name: "trims whitespace", input: "  padded \t\n", expected: "padded"},
		{name: "trim happens before the length check", input: " " + strings.Repeat("a", 250) + " ", expected: strings.Repeat("a", 250)},
		{name: "empty", input: "", err: description.ErrInvalid},
		{name: "only whitespace", input: "   ", err: description.ErrInvalid},
		{name: "too long", input: strings.Repeat("a", 251), err: description.ErrInvalid},
		{name: "too long in runes", input: strings.Repeat("é", 251), err: description.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := description.Parse(tc.input)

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
	assert.Equal(t, description.Description("text"), description.MustParse(" text "))
	assert.Panics(t, func() { description.MustParse("") })
}

func Test_Validate(t *testing.T) {
	assert.NoError(t, description.Description("a").Validate())
	assert.ErrorIs(t, description.Description("").Validate(), description.ErrInvalid)
	assert.ErrorIs(t, description.Description(strings.Repeat("a", 251)).Validate(), description.ErrInvalid)
}

func Test_IsZero(t *testing.T) {
	assert.True(t, description.Description("").IsZero())
	assert.False(t, description.Description("a").IsZero())
}

func Test_Text(t *testing.T) {
	data, err := description.Description("text").MarshalText()
	assert.NoError(t, err)
	assert.Equal(t, "text", string(data))

	var actual description.Description
	assert.NoError(t, actual.UnmarshalText([]byte(" text ")))
	assert.Equal(t, description.Description("text"), actual)

	assert.ErrorIs(t, actual.UnmarshalText([]byte("")), description.ErrInvalid)
	assert.Equal(t, description.Description("text"), actual, "unchanged on error")
}

func Test_JSON(t *testing.T) {
	type wrapper struct {
		Description description.Description `json:"description"`
	}

	expected := wrapper{Description: "A description."}

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"description":"A description."}`, string(data))

	var actual wrapper
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)
}

func Test_UnmarshalJSON(t *testing.T) {
	start := description.Description("start")

	tcs := []struct {
		name     string
		input    string
		expected description.Description
		err      error
	}{
		{name: "string", input: `"text"`, expected: "text"},
		{name: "trims", input: `"  text  "`, expected: "text"},
		{name: "null leaves value unchanged", input: `null`, expected: start},
		{name: "empty string", input: `""`, expected: start, err: description.ErrInvalid},
		{name: "too long", input: `"` + strings.Repeat("a", 251) + `"`, expected: start, err: description.ErrInvalid},
		{name: "number", input: `123`, expected: start, err: description.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := start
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

func Test_Value_Scan(t *testing.T) {
	value, err := description.Description("text").Value()
	assert.NoError(t, err)
	assert.Equal(t, "text", value)

	var actual description.Description
	assert.NoError(t, actual.Scan("text"))
	assert.Equal(t, description.Description("text"), actual)

	assert.NoError(t, actual.Scan([]byte("bytes")))
	assert.Equal(t, description.Description("bytes"), actual)

	assert.ErrorIs(t, actual.Scan(""), description.ErrInvalid)
	assert.ErrorIs(t, actual.Scan(42), description.ErrInvalid)
}
