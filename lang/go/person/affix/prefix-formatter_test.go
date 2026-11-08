package affix_test

import (
	"encoding/json"
	"errors"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_NewPrefixFormatter(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")

	tcs := []struct {
		name       string
		fname      string
		categories []affix.PrefixCategory
		separator  string
		errs       []error
	}{
		{name: "no categories", fname: "All", separator: " "},
		{name: "with categories", fname: "Common", categories: []affix.PrefixCategory{common}, separator: " "},
		{name: "name empty", separator: " ", errs: []error{affix.ErrName}},
		{name: "separator empty", fname: "All", errs: []error{affix.ErrSeparator}},
		{
			name:       "invalid category",
			fname:      "All",
			categories: []affix.PrefixCategory{{Category: affix.Category{Id: id.New()}}},
			separator:  " ",
			errs:       []error{affix.ErrCategories, affix.ErrInvalidCategory, affix.ErrName},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := affix.NewPrefixFormatter(tc.fname, "", true, tc.categories, tc.separator)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidFormatter)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.PrefixFormatter{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.fname, actual.Name)
			assert.True(tt, actual.Abbreviate)
			assert.Equal(tt, optioner.OfSlice(tc.categories), actual.Categories)
			assert.Equal(tt, tc.separator, actual.Separator)
		})
	}
}

func Test_PrefixFormatter_Validate_categories_empty(t *testing.T) {
	formatter := affix.MustNewPrefixFormatter("All", "", false, nil, " ")
	formatter.Categories = optioner.Some([]affix.PrefixCategory{})

	err := formatter.Validate()

	assert.ErrorIs(t, err, affix.ErrInvalidFormatter)
	assert.ErrorIs(t, err, affix.ErrCategories)
}

func Test_PrefixFormatter_Format(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	other := affix.MustNewPrefixCategory("Other", "")

	a := affix.MustNewPrefix("Alpha", []string{"A.", "Al"}, "", common)
	b := affix.MustNewPrefix("Bravo", nil, "", common)
	c := affix.MustNewPrefix("Charlie", []string{"C."}, "", other)

	tcs := []struct {
		name       string
		abbreviate bool
		categories []affix.PrefixCategory
		separator  string
		input      []affix.Prefix
		expected   string
	}{
		{name: "names", separator: " ", input: []affix.Prefix{a, b, c}, expected: "Alpha Bravo Charlie"},
		{name: "primary abbreviations", abbreviate: true, separator: " ", input: []affix.Prefix{a, b, c}, expected: "A. Bravo C."},
		{name: "keeps input order", separator: ", ", input: []affix.Prefix{c, a}, expected: "Charlie, Alpha"},
		{name: "filters by category", abbreviate: true, categories: []affix.PrefixCategory{common}, separator: " ", input: []affix.Prefix{a, b, c}, expected: "A. Bravo"},
		{name: "several categories", categories: []affix.PrefixCategory{other, common}, separator: " ", input: []affix.Prefix{a, c}, expected: "Alpha Charlie"},
		{name: "nothing kept", categories: []affix.PrefixCategory{other}, separator: " ", input: []affix.Prefix{a, b}, expected: ""},
		{name: "empty input", separator: " ", expected: ""},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			formatter := affix.MustNewPrefixFormatter("Test", "", tc.abbreviate, tc.categories, tc.separator)
			assert.Equal(tt, tc.expected, formatter.Format(tc.input))
		})
	}
}

func Test_PrefixFormatter_Format_matches_by_id(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	sameName := affix.MustNewPrefixCategory("Common", "")
	formatter := affix.MustNewPrefixFormatter("Test", "", false, []affix.PrefixCategory{common}, " ")

	input := []affix.Prefix{
		affix.MustNewPrefix("Alpha", nil, "", common),
		affix.MustNewPrefix("Bravo", nil, "", sameName),
	}

	assert.Equal(t, "Alpha", formatter.Format(input))
}

func Test_ParsePrefixPattern(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	degree := affix.MustNewPrefixCategory("Academic Degree", "")
	twin := affix.MustNewPrefixCategory("COMMON", "")
	all := []affix.PrefixCategory{common, degree}

	tcs := []struct {
		name       string
		pattern    string
		categories []affix.PrefixCategory
		abbreviate bool
		expected   optioner.Option[[]affix.PrefixCategory]
		errs       []error
	}{
		{name: "kind only", pattern: "{prefix}", categories: all, expected: optioner.None[[]affix.PrefixCategory]()},
		{name: "abbreviate", pattern: "{prefix.abbr}", categories: all, abbreviate: true, expected: optioner.None[[]affix.PrefixCategory]()},
		{name: "one category ignoring case", pattern: "{prefix.abbr:common}", categories: all, abbreviate: true, expected: optioner.Some([]affix.PrefixCategory{common})},
		{name: "several categories in pattern order", pattern: "{prefix:academic degree, Common}", categories: all, expected: optioner.Some([]affix.PrefixCategory{degree, common})},
		{name: "no match", pattern: "prefix", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "text around", pattern: "x{prefix}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "empty list", pattern: "{prefix:}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "unknown flag", pattern: "{prefix.long}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "wrong kind", pattern: "{suffix.abbr}", categories: all, errs: []error{affix.ErrPatternKind}},
		{name: "empty name", pattern: "{prefix:common, }", categories: all, errs: []error{affix.ErrPatternCategory}},
		{name: "unknown name", pattern: "{prefix:honorific}", categories: all, errs: []error{affix.ErrPatternCategory}},
		{name: "ambiguous name", pattern: "{prefix:common}", categories: []affix.PrefixCategory{common, twin}, errs: []error{affix.ErrPatternCategory}},
		{name: "repeated name", pattern: "{prefix:common,COMMON}", categories: all, errs: []error{affix.ErrPatternCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			abbreviate, actual, err := affix.ParsePrefixPattern(tc.pattern, tc.categories)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidPattern)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.abbreviate, abbreviate)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_PrefixFormatter_Pattern(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	degree := affix.MustNewPrefixCategory("Academic Degree", "")
	all := []affix.PrefixCategory{common, degree}

	tcs := []struct {
		name       string
		abbreviate bool
		categories []affix.PrefixCategory
		expected   string
	}{
		{name: "kind only", expected: "{prefix}"},
		{name: "abbreviate", abbreviate: true, expected: "{prefix.abbr}"},
		{name: "categories", abbreviate: true, categories: []affix.PrefixCategory{common, degree}, expected: "{prefix.abbr:Common,Academic Degree}"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			formatter := affix.MustNewPrefixFormatter("Test", "", tc.abbreviate, tc.categories, " ")
			actual := formatter.Pattern()
			assert.Equal(tt, tc.expected, actual)

			abbreviate, categories, err := affix.ParsePrefixPattern(actual, all)
			assert.NoError(tt, err)
			assert.Equal(tt, formatter.Abbreviate, abbreviate)
			assert.Equal(tt, formatter.Categories, categories)
		})
	}
}

func Test_PrefixFormatter_JSON(t *testing.T) {
	const rawId = "b12e7628-35b0-4ae5-b2d9-0f34f4828229"
	const rawCategoryId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	category := affix.PrefixCategory{Category: affix.Category{Id: id.MustParse(rawCategoryId), Name: "Common"}}
	categoryJSON := `{"id":"` + rawCategoryId + `","name":"Common"}`

	tcs := []struct {
		name     string
		input    affix.PrefixFormatter
		expected string
	}{
		{
			name:     "absent fields are omitted",
			input:    affix.PrefixFormatter{AffixFormatter: affix.AffixFormatter{Id: id.MustParse(rawId), Name: "All", Separator: " "}},
			expected: `{"id":"` + rawId + `","name":"All","abbreviate":false,"separator":" "}`,
		},
		{
			name: "all fields",
			input: affix.PrefixFormatter{
				AffixFormatter: affix.AffixFormatter{
					Id:          id.MustParse(rawId),
					Name:        "Common",
					Description: optioner.Some("Common affixes"),
					Abbreviate:  true,
					Separator:   " ",
				},
				Categories: optioner.Some([]affix.PrefixCategory{category}),
			},
			expected: `{"id":"` + rawId + `","name":"Common","description":"Common affixes","abbreviate":true,"separator":" ","categories":[` + categoryJSON + `]}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.PrefixFormatter
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_PrefixFormatter_UnmarshalJSON_invalid(t *testing.T) {
	const rawId = `"b12e7628-35b0-4ae5-b2d9-0f34f4828229"`

	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "missing id", input: `{"name":"All","separator":" "}`, err: affix.ErrId},
		{name: "missing name", input: `{"id":` + rawId + `,"separator":" "}`, err: affix.ErrName},
		{name: "missing separator", input: `{"id":` + rawId + `,"name":"All"}`, err: affix.ErrSeparator},
		{name: "empty categories", input: `{"id":` + rawId + `,"name":"All","separator":" ","categories":[]}`, err: affix.ErrCategories},
		{name: "invalid category", input: `{"id":` + rawId + `,"name":"All","separator":" ","categories":[{"id":` + rawId + `,"name":""}]}`, err: affix.ErrInvalidCategory},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			var actual affix.PrefixFormatter
			err := json.Unmarshal([]byte(tc.input), &actual)

			assert.ErrorIs(tt, err, tc.err)
			assert.Equal(tt, affix.PrefixFormatter{}, actual)
		})
	}
}

func Test_PrefixFormatter_UnmarshalJSON_null(t *testing.T) {
	expected := affix.MustNewPrefixFormatter("All", "", false, nil, " ")
	actual := expected

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual)
}

func Test_PrefixFormatterDto_ToDto(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	model := affix.MustNewPrefixFormatter("Common", "", true, []affix.PrefixCategory{common}, " ")

	dto := model.ToDto()

	assert.Equal(t, model.AffixFormatter, dto.AffixFormatter)
	assert.Equal(t, optioner.Some([]id.ID{common.Id}), dto.Categories)
	assert.Equal(t, optioner.None[[]id.ID](), affix.MustNewPrefixFormatter("All", "", false, nil, " ").ToDto().Categories)
}

func Test_PrefixFormatterDto_ToModel(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	invalidCategory := affix.PrefixCategory{Category: affix.Category{Id: id.New()}}
	errNotFound := errors.New("not found")

	categories := resolver.Func[id.ID, affix.PrefixCategory](func(i id.ID) (affix.PrefixCategory, error) {
		switch i {
		case common.Id:
			return common, nil
		case invalidCategory.Id:
			return invalidCategory, nil
		}

		return affix.PrefixCategory{}, errNotFound
	})

	filtered := affix.MustNewPrefixFormatter("Common", "", true, []affix.PrefixCategory{common}, " ")
	unfiltered := affix.MustNewPrefixFormatter("All", "", false, nil, " ")

	tcs := []struct {
		name       string
		input      affix.PrefixFormatterDto
		categories resolver.Resolver[id.ID, affix.PrefixCategory]
		expected   affix.PrefixFormatter
		errs       []error
	}{
		{name: "round trip", input: filtered.ToDto(), categories: categories, expected: filtered},
		{name: "no categories needs no resolver", input: unfiltered.ToDto(), expected: unfiltered},
		{
			name:       "invalid dto",
			input:      affix.PrefixFormatterDto{AffixFormatter: affix.AffixFormatter{Id: id.New()}, Categories: optioner.Some([]id.ID{{}})},
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrName, affix.ErrSeparator, affix.ErrCategories, id.ErrInvalid},
		},
		{
			name:       "empty categories",
			input:      affix.PrefixFormatterDto{AffixFormatter: unfiltered.AffixFormatter, Categories: optioner.Some([]id.ID{})},
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrCategories},
		},
		{
			name:       "unknown category",
			input:      affix.PrefixFormatterDto{AffixFormatter: filtered.AffixFormatter, Categories: optioner.Some([]id.ID{id.New()})},
			categories: categories,
			errs:       []error{resolver.ErrResolve, errNotFound},
		},
		{
			name:       "invalid resolved category",
			input:      affix.PrefixFormatterDto{AffixFormatter: filtered.AffixFormatter, Categories: optioner.Some([]id.ID{invalidCategory.Id})},
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrCategories, affix.ErrInvalidCategory},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.input.ToModel(tc.categories)

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.PrefixFormatter{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_PrefixFormatterDto_JSON(t *testing.T) {
	model := affix.MustNewPrefixFormatter("Common", "", true, []affix.PrefixCategory{affix.MustNewPrefixCategory("Common", "")}, " ")
	dto := model.ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"categories":["`+model.Categories.Get()[0].Id.String()+`"]`)

	var actual affix.PrefixFormatterDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	var invalid affix.PrefixFormatterDto
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":"All","separator":" "}`), &invalid), affix.ErrId)
	assert.Equal(t, affix.PrefixFormatterDto{}, invalid)

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
