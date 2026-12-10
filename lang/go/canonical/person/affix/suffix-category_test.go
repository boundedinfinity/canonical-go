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

func Test_SuffixCategory_Validate(t *testing.T) {
	valid := func(fn func(*affix.SuffixCategory)) affix.SuffixCategory {
		c := affix.SuffixCategory{Id: id.MustParse("0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"), Name: "Generational"}
		fn(&c)
		return c
	}

	tcs := []struct {
		name  string
		input affix.SuffixCategory
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.SuffixCategory) {})},
		{name: "with description", input: valid(func(c *affix.SuffixCategory) {
			c.Description = optioner.Some(description.Description("Family relationships."))
		})},
		{name: "nil id is valid", input: valid(func(c *affix.SuffixCategory) { c.Id = id.Zero() })},
		{name: "name max counts runes", input: valid(func(c *affix.SuffixCategory) { c.Name = strings.Repeat("é", 30) })},
		{name: "name empty", input: valid(func(c *affix.SuffixCategory) { c.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(c *affix.SuffixCategory) { c.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrName}},
		{name: "description empty", input: valid(func(c *affix.SuffixCategory) { c.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "description too long", input: valid(func(c *affix.SuffixCategory) {
			c.Description = optioner.Some(description.Description(strings.Repeat("a", 251)))
		}), errs: []error{affix.ErrDescription}},
		{name: "reports every failure", input: affix.SuffixCategory{Description: optioner.Some(description.Description(""))}, errs: []error{affix.ErrName, affix.ErrDescription}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidSuffixCategory)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewSuffixCategory(t *testing.T) {
	actual, err := affix.NewSuffixCategory("Generational", "  Family relationships. ")
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "Generational", actual.Name)
	assert.Equal(t, optioner.Some(description.Description("Family relationships.")), actual.Description)

	blank, err := affix.NewSuffixCategory("Generational", "  ")
	assert.NoError(t, err)
	assert.False(t, blank.Description.Defined())

	invalid, err := affix.NewSuffixCategory("", "")
	assert.ErrorIs(t, err, affix.ErrName)
	assert.Equal(t, affix.SuffixCategory{}, invalid)

	assert.Panics(t, func() { affix.MustNewSuffixCategory("", "") })
}

func Test_SuffixCategory_JSON(t *testing.T) {
	const rawId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	tcs := []struct {
		name     string
		input    affix.SuffixCategory
		expected string
	}{
		{
			name:     "absent description is omitted",
			input:    affix.SuffixCategory{Id: id.MustParse(rawId), Name: "Generational"},
			expected: `{"id":"` + rawId + `","name":"Generational"}`,
		},
		{
			name:     "all fields",
			input:    affix.SuffixCategory{Id: id.MustParse(rawId), Name: "Generational", Description: optioner.Some(description.Description("Family relationships."))},
			expected: `{"id":"` + rawId + `","name":"Generational","description":"Family relationships."}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.SuffixCategory
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_SuffixCategory_UnmarshalJSON_invalid(t *testing.T) {
	start := affix.MustNewSuffixCategory("Start", "")

	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "missing name", input: `{"id":"0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"}`, err: affix.ErrName},
		{name: "empty description", input: `{"name":"Generational","description":""}`, err: description.ErrInvalid},
		{name: "bad id", input: `{"id":"nope","name":"Generational"}`, err: id.ErrInvalid},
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
