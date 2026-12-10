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

func Test_Suffix_Validate(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")

	valid := func(fn func(*affix.Suffix)) affix.Suffix {
		p := affix.Suffix{Id: id.MustParse("b5a5b96c-5955-44c4-8d53-2c7fd1090a02"), Name: "Junior", Category: category}
		fn(&p)
		return p
	}

	tcs := []struct {
		name  string
		input affix.Suffix
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.Suffix) {})},
		{name: "all fields", input: valid(func(p *affix.Suffix) {
			p.Abbreviations = optioner.Some([]string{"Jr.", "Jr"})
			p.Description = optioner.Some(description.Description("A son with his father's name."))
		})},
		{name: "nil id is valid", input: valid(func(p *affix.Suffix) { p.Id = id.Zero() })},
		{name: "name max counts runes", input: valid(func(p *affix.Suffix) { p.Name = strings.Repeat("é", 50) })},
		{name: "abbreviation max counts runes", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{strings.Repeat("é", 10)}) })},
		{name: "abbreviations differing only by case are unique", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{"Jr", "JR"}) })},
		{name: "name empty", input: valid(func(p *affix.Suffix) { p.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(p *affix.Suffix) { p.Name = strings.Repeat("a", 51) }), errs: []error{affix.ErrName}},
		{name: "abbreviations empty", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation empty", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{"Jr.", ""}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation too long", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{strings.Repeat("a", 11)}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation repeated", input: valid(func(p *affix.Suffix) { p.Abbreviations = optioner.Some([]string{"Jr.", "Jr", "Jr."}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "description empty", input: valid(func(p *affix.Suffix) { p.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "category missing", input: valid(func(p *affix.Suffix) { p.Category = affix.SuffixCategory{} }), errs: []error{affix.ErrCategory, affix.ErrInvalidSuffixCategory}},
		{name: "category invalid", input: valid(func(p *affix.Suffix) { p.Category.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrCategory, affix.ErrName}},
		{name: "reports every failure", input: affix.Suffix{Abbreviations: optioner.Some([]string{})}, errs: []error{affix.ErrName, affix.ErrAbbreviations, affix.ErrCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidSuffix)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewSuffix(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")

	actual, err := affix.NewSuffix("Junior", []string{"Jr."}, " A son with his father's name. ", category)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "Junior", actual.Name)
	assert.Equal(t, optioner.Some([]string{"Jr."}), actual.Abbreviations)
	assert.Equal(t, optioner.Some(description.Description("A son with his father's name.")), actual.Description)
	assert.Equal(t, category, actual.Category)

	bare, err := affix.NewSuffix("Esquire", nil, "", category)
	assert.NoError(t, err)
	assert.False(t, bare.Abbreviations.Defined())
	assert.False(t, bare.Description.Defined())

	invalid, err := affix.NewSuffix("", nil, "", affix.SuffixCategory{})
	assert.ErrorIs(t, err, affix.ErrName)
	assert.ErrorIs(t, err, affix.ErrCategory)
	assert.Equal(t, affix.Suffix{}, invalid)

	assert.Panics(t, func() { affix.MustNewSuffix("", nil, "", category) })
}

func Test_Suffix_PrimaryAbbreviation(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")

	assert.Equal(t, optioner.Some("Jr."), affix.MustNewSuffix("Junior", []string{"Jr.", "Jr"}, "", category).PrimaryAbbreviation())
	assert.Equal(t, optioner.None[string](), affix.MustNewSuffix("Esquire", nil, "", category).PrimaryAbbreviation())
}

func Test_Suffix_JSON(t *testing.T) {
	const rawId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"
	const rawCategoryId = "0c8f550e-3a73-4191-b1b7-77caff469e97"

	category := affix.SuffixCategory{Id: id.MustParse(rawCategoryId), Name: "Generational"}
	categoryJSON := `{"id":"` + rawCategoryId + `","name":"Generational"}`

	tcs := []struct {
		name     string
		input    affix.Suffix
		expected string
	}{
		{
			name:     "absent fields are omitted",
			input:    affix.Suffix{Id: id.MustParse(rawId), Name: "Esquire", Category: category},
			expected: `{"id":"` + rawId + `","name":"Esquire","category":` + categoryJSON + `}`,
		},
		{
			name: "all fields",
			input: affix.Suffix{
				Id:            id.MustParse(rawId),
				Name:          "Junior",
				Abbreviations: optioner.Some([]string{"Jr."}),
				Description:   optioner.Some(description.Description("A son with his father's name.")),
				Category:      category,
			},
			expected: `{"id":"` + rawId + `","name":"Junior","abbreviations":["Jr."],"description":"A son with his father's name.","category":` + categoryJSON + `}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.Suffix
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_Suffix_UnmarshalJSON_invalid(t *testing.T) {
	start := affix.MustNewSuffix("Start", nil, "", affix.MustNewSuffixCategory("Generational", ""))
	const category = `"category":{"name":"Generational"}`

	tcs := []struct {
		name  string
		input string
		errs  []error
	}{
		{name: "missing name", input: `{` + category + `}`, errs: []error{affix.ErrName}},
		{name: "missing category", input: `{"name":"Junior"}`, errs: []error{affix.ErrCategory}},
		{name: "invalid category", input: `{"name":"Junior","category":{"name":""}}`, errs: []error{affix.ErrInvalidSuffixCategory}},
		{name: "empty abbreviations", input: `{"name":"Junior","abbreviations":[],` + category + `}`, errs: []error{affix.ErrAbbreviations}},
		{name: "repeated abbreviation", input: `{"name":"Junior","abbreviations":["Jr.","Jr."],` + category + `}`, errs: []error{affix.ErrAbbreviations}},
		{name: "empty description", input: `{"name":"Junior","description":"",` + category + `}`, errs: []error{description.ErrInvalid}},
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
