package affix_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_PrefixCategory_Validate(t *testing.T) {
	valid := func(fn func(*affix.PrefixCategory)) affix.PrefixCategory {
		c := affix.PrefixCategory{Id: id.MustParse("0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"), Name: "Common"}
		fn(&c)
		return c
	}

	tcs := []struct {
		name  string
		input affix.PrefixCategory
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.PrefixCategory) {})},
		{name: "with description", input: valid(func(c *affix.PrefixCategory) {
			c.Description = optioner.Some(description.Description("Everyday titles."))
		})},
		{name: "nil id is valid", input: valid(func(c *affix.PrefixCategory) { c.Id = id.Zero() })},
		{name: "name max counts runes", input: valid(func(c *affix.PrefixCategory) { c.Name = strings.Repeat("é", 30) })},
		{name: "name empty", input: valid(func(c *affix.PrefixCategory) { c.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(c *affix.PrefixCategory) { c.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrName}},
		{name: "description empty", input: valid(func(c *affix.PrefixCategory) { c.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "description too long", input: valid(func(c *affix.PrefixCategory) {
			c.Description = optioner.Some(description.Description(strings.Repeat("a", 251)))
		}), errs: []error{affix.ErrDescription}},
		{name: "reports every failure", input: affix.PrefixCategory{Description: optioner.Some(description.Description(""))}, errs: []error{affix.ErrName, affix.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidPrefixCategory)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewPrefixCategory(t *testing.T) {
	actual, err := affix.NewPrefixCategory("Common", "  Everyday titles. ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "Common", actual.Name)
	assert.Equal(t, optioner.Some(description.Description("Everyday titles.")), actual.Description)

	blank, err := affix.NewPrefixCategory("Common", "  ")
	assert.NoError(t, err)
	assert.False(t, blank.Description.Defined())

	invalid, err := affix.NewPrefixCategory("", "")
	assert.ErrorIs(t, err, affix.ErrName)
	assert.Equal(t, affix.PrefixCategory{}, invalid)

	assert.Panics(t, func() { affix.MustNewPrefixCategory("", "") })
}

func Test_PrefixCategory_JSON(t *testing.T) {
	const rawId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	tcs := []struct {
		name     string
		input    affix.PrefixCategory
		expected string
	}{
		{
			name:     "absent description is omitted",
			input:    affix.PrefixCategory{Id: id.MustParse(rawId), Name: "Common"},
			expected: `{"id":"` + rawId + `","name":"Common"}`,
		},
		{
			name:     "all fields",
			input:    affix.PrefixCategory{Id: id.MustParse(rawId), Name: "Common", Description: optioner.Some(description.Description("Everyday titles."))},
			expected: `{"id":"` + rawId + `","name":"Common","description":"Everyday titles."}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.PrefixCategory
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_PrefixCategory_UnmarshalJSON_invalid(t *testing.T) {
	start := affix.MustNewPrefixCategory("Start", "")

	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "missing name", input: `{"id":"0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"}`, err: affix.ErrName},
		{name: "empty description", input: `{"name":"Common","description":""}`, err: description.ErrInvalid},
		{name: "bad id", input: `{"id":"nope","name":"Common"}`, err: id.ErrInvalid},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := start
			assert.ErrorIs(tt, json.Unmarshal([]byte(tc.input), &actual), tc.err)
			assert.Equal(tt, start, actual, "unchanged on error")
		})
	}

	actual := start
	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, start, actual)
}
