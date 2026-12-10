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

func Test_Prefix_Validate(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")

	valid := func(fn func(*affix.Prefix)) affix.Prefix {
		p := affix.Prefix{Id: id.MustParse("b5a5b96c-5955-44c4-8d53-2c7fd1090a02"), Name: "Mister", Category: category}
		fn(&p)
		return p
	}

	tcs := []struct {
		name  string
		input affix.Prefix
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.Prefix) {})},
		{name: "all fields", input: valid(func(p *affix.Prefix) {
			p.Abbreviations = optioner.Some([]string{"Mr.", "Mr"})
			p.Description = optioner.Some(description.Description("A title for a man."))
		})},
		{name: "nil id is valid", input: valid(func(p *affix.Prefix) { p.Id = id.Zero() })},
		{name: "name max counts runes", input: valid(func(p *affix.Prefix) { p.Name = strings.Repeat("é", 50) })},
		{name: "abbreviation max counts runes", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{strings.Repeat("é", 10)}) })},
		{name: "abbreviations differing only by case are unique", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{"Mr", "MR"}) })},
		{name: "name empty", input: valid(func(p *affix.Prefix) { p.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(p *affix.Prefix) { p.Name = strings.Repeat("a", 51) }), errs: []error{affix.ErrName}},
		{name: "abbreviations empty", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation empty", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{"Mr.", ""}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation too long", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{strings.Repeat("a", 11)}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation repeated", input: valid(func(p *affix.Prefix) { p.Abbreviations = optioner.Some([]string{"Mr.", "Mr", "Mr."}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "description empty", input: valid(func(p *affix.Prefix) { p.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "category missing", input: valid(func(p *affix.Prefix) { p.Category = affix.PrefixCategory{} }), errs: []error{affix.ErrCategory, affix.ErrInvalidPrefixCategory}},
		{name: "category invalid", input: valid(func(p *affix.Prefix) { p.Category.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrCategory, affix.ErrName}},
		{name: "reports every failure", input: affix.Prefix{Abbreviations: optioner.Some([]string{})}, errs: []error{affix.ErrName, affix.ErrAbbreviations, affix.ErrCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidPrefix)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewPrefix(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")

	actual, err := affix.NewPrefix("Mister", []string{"Mr."}, " A title for a man. ", category)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "Mister", actual.Name)
	assert.Equal(t, optioner.Some([]string{"Mr."}), actual.Abbreviations)
	assert.Equal(t, optioner.Some(description.Description("A title for a man.")), actual.Description)
	assert.Equal(t, category, actual.Category)

	bare, err := affix.NewPrefix("Dame", nil, "", category)
	assert.NoError(t, err)
	assert.False(t, bare.Abbreviations.Defined())
	assert.False(t, bare.Description.Defined())

	invalid, err := affix.NewPrefix("", nil, "", affix.PrefixCategory{})
	assert.ErrorIs(t, err, affix.ErrName)
	assert.ErrorIs(t, err, affix.ErrCategory)
	assert.Equal(t, affix.Prefix{}, invalid)

	assert.Panics(t, func() { affix.MustNewPrefix("", nil, "", category) })
}

func Test_Prefix_PrimaryAbbreviation(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")

	assert.Equal(t, optioner.Some("Mr."), affix.MustNewPrefix("Mister", []string{"Mr.", "Mr"}, "", category).PrimaryAbbreviation())
	assert.Equal(t, optioner.None[string](), affix.MustNewPrefix("Dame", nil, "", category).PrimaryAbbreviation())
}

func Test_Prefix_JSON(t *testing.T) {
	const rawId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"
	const rawCategoryId = "0c8f550e-3a73-4191-b1b7-77caff469e97"

	category := affix.PrefixCategory{Id: id.MustParse(rawCategoryId), Name: "Common"}
	categoryJSON := `{"id":"` + rawCategoryId + `","name":"Common"}`

	tcs := []struct {
		name     string
		input    affix.Prefix
		expected string
	}{
		{
			name:     "absent fields are omitted",
			input:    affix.Prefix{Id: id.MustParse(rawId), Name: "Dame", Category: category},
			expected: `{"id":"` + rawId + `","name":"Dame","category":` + categoryJSON + `}`,
		},
		{
			name: "all fields",
			input: affix.Prefix{
				Id:            id.MustParse(rawId),
				Name:          "Mister",
				Abbreviations: optioner.Some([]string{"Mr."}),
				Description:   optioner.Some(description.Description("A title for a man.")),
				Category:      category,
			},
			expected: `{"id":"` + rawId + `","name":"Mister","abbreviations":["Mr."],"description":"A title for a man.","category":` + categoryJSON + `}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.Prefix
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_Prefix_UnmarshalJSON_invalid(t *testing.T) {
	start := affix.MustNewPrefix("Start", nil, "", affix.MustNewPrefixCategory("Common", ""))
	const category = `"category":{"name":"Common"}`

	tcs := []struct {
		name  string
		input string
		errs  []error
	}{
		{name: "missing name", input: `{` + category + `}`, errs: []error{affix.ErrName}},
		{name: "missing category", input: `{"name":"Mister"}`, errs: []error{affix.ErrCategory}},
		{name: "invalid category", input: `{"name":"Mister","category":{"name":""}}`, errs: []error{affix.ErrInvalidPrefixCategory}},
		{name: "empty abbreviations", input: `{"name":"Mister","abbreviations":[],` + category + `}`, errs: []error{affix.ErrAbbreviations}},
		{name: "repeated abbreviation", input: `{"name":"Mister","abbreviations":["Mr.","Mr."],` + category + `}`, errs: []error{affix.ErrAbbreviations}},
		{name: "empty description", input: `{"name":"Mister","description":"",` + category + `}`, errs: []error{description.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := start
			err := json.Unmarshal([]byte(tc.input), &actual)

			for _, e := range tc.errs {
				assert.ErrorIs(tt, err, e)
			}
			assert.Equal(tt, start, actual, "unchanged on error")
		})
	}

	actual := start
	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, start, actual)
}
