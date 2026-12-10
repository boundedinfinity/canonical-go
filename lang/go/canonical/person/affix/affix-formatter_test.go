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

func Test_AffixFormatter_Validate(t *testing.T) {
	validId := id.MustParse("b12e7628-35b0-4ae5-b2d9-0f34f4828229")
	common := affix.MustNewPrefixCategory("Common", "")
	other := affix.MustNewPrefixCategory("Other", "")
	generational := affix.MustNewSuffixCategory("Generational", "")

	valid := func(fn func(*affix.AffixFormatter)) affix.AffixFormatter {
		f := affix.AffixFormatter{Id: validId, Kind: affix.KindPrefix, Name: "Common", Separator: " "}
		fn(&f)
		return f
	}

	tcs := []struct {
		name  string
		input affix.AffixFormatter
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.AffixFormatter) {})},
		{name: "suffix kind", input: valid(func(f *affix.AffixFormatter) { f.Kind = affix.KindSuffix })},
		{name: "all fields", input: valid(func(f *affix.AffixFormatter) {
			f.Description = optioner.Some(description.Description("Common prefixes"))
			f.Abbreviate = true
			f.Categories = optioner.Some([]affix.AffixCategory{common, other})
		})},
		{name: "suffix categories", input: valid(func(f *affix.AffixFormatter) {
			f.Kind = affix.KindSuffix
			f.Categories = optioner.Some([]affix.AffixCategory{generational})
		})},
		{name: "nil id is valid", input: valid(func(f *affix.AffixFormatter) { f.Id = id.Zero() })},
		{name: "name max counts runes", input: valid(func(f *affix.AffixFormatter) { f.Name = strings.Repeat("é", 30) })},
		{name: "description max", input: valid(func(f *affix.AffixFormatter) {
			f.Description = optioner.Some(description.Description(strings.Repeat("a", 250)))
		})},
		{name: "description min", input: valid(func(f *affix.AffixFormatter) { f.Description = optioner.Some(description.Description("a")) })},
		{name: "separator max", input: valid(func(f *affix.AffixFormatter) { f.Separator = strings.Repeat("-", 10) })},
		{name: "kind empty", input: valid(func(f *affix.AffixFormatter) { f.Kind = "" }), errs: []error{affix.ErrKind}},
		{name: "kind unknown", input: valid(func(f *affix.AffixFormatter) { f.Kind = "infix" }), errs: []error{affix.ErrKind}},
		{name: "kind is case sensitive", input: valid(func(f *affix.AffixFormatter) { f.Kind = "Prefix" }), errs: []error{affix.ErrKind}},
		{name: "name empty", input: valid(func(f *affix.AffixFormatter) { f.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(f *affix.AffixFormatter) { f.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrName}},
		{name: "description empty", input: valid(func(f *affix.AffixFormatter) { f.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "description too long", input: valid(func(f *affix.AffixFormatter) {
			f.Description = optioner.Some(description.Description(strings.Repeat("a", 251)))
		}), errs: []error{affix.ErrDescription, description.ErrInvalid}},
		{name: "categories empty", input: valid(func(f *affix.AffixFormatter) { f.Categories = optioner.Some([]affix.AffixCategory{}) }), errs: []error{affix.ErrCategories}},
		{name: "category invalid", input: valid(func(f *affix.AffixFormatter) {
			f.Categories = optioner.Some([]affix.AffixCategory{affix.PrefixCategory{Id: id.Random()}})
		}), errs: []error{affix.ErrCategories, affix.ErrInvalidPrefixCategory, affix.ErrName}},
		{name: "category missing", input: valid(func(f *affix.AffixFormatter) { f.Categories = optioner.Some([]affix.AffixCategory{nil}) }), errs: []error{affix.ErrCategories}},
		{name: "category repeated", input: valid(func(f *affix.AffixFormatter) {
			f.Categories = optioner.Some([]affix.AffixCategory{common, other, common})
		}), errs: []error{affix.ErrCategories}},
		{name: "suffix category on a prefix formatter", input: valid(func(f *affix.AffixFormatter) {
			f.Categories = optioner.Some([]affix.AffixCategory{common, generational})
		}), errs: []error{affix.ErrCategoryKind}},
		{name: "prefix category on a suffix formatter", input: valid(func(f *affix.AffixFormatter) {
			f.Kind = affix.KindSuffix
			f.Categories = optioner.Some([]affix.AffixCategory{common})
		}), errs: []error{affix.ErrCategoryKind}},
		{name: "separator empty", input: valid(func(f *affix.AffixFormatter) { f.Separator = "" }), errs: []error{affix.ErrSeparator}},
		{name: "separator too long", input: valid(func(f *affix.AffixFormatter) { f.Separator = strings.Repeat("-", 11) }), errs: []error{affix.ErrSeparator}},
		{
			name:  "reports every failure",
			input: affix.AffixFormatter{Description: optioner.Some(description.Description(""))},
			errs:  []error{affix.ErrKind, affix.ErrName, affix.ErrDescription, affix.ErrSeparator},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidFormatter)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NewAffixFormatter(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	generational := affix.MustNewSuffixCategory("Generational", "")

	tcs := []struct {
		name       string
		kind       affix.Kind
		fname      string
		desc       string
		categories []affix.AffixCategory
		separator  string
		expected   optioner.Option[description.Description]
		errs       []error
	}{
		{name: "no categories", kind: affix.KindPrefix, fname: "All", separator: " "},
		{name: "prefix categories", kind: affix.KindPrefix, fname: "Common", categories: []affix.AffixCategory{common}, separator: " "},
		{name: "suffix categories", kind: affix.KindSuffix, fname: "Generational", categories: []affix.AffixCategory{generational}, separator: " "},
		{name: "description is trimmed", kind: affix.KindPrefix, fname: "All", desc: "  All prefixes ", separator: " ", expected: optioner.Some(description.Description("All prefixes"))},
		{name: "blank description is absent", kind: affix.KindPrefix, fname: "All", desc: "   ", separator: " "},
		{name: "kind invalid", kind: "infix", fname: "All", separator: " ", errs: []error{affix.ErrKind}},
		{name: "name empty", kind: affix.KindPrefix, separator: " ", errs: []error{affix.ErrName}},
		{name: "separator empty", kind: affix.KindPrefix, fname: "All", errs: []error{affix.ErrSeparator}},
		{name: "wrong category kind", kind: affix.KindSuffix, fname: "All", categories: []affix.AffixCategory{common}, separator: " ", errs: []error{affix.ErrCategoryKind}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := affix.NewAffixFormatter(tc.kind, tc.fname, tc.desc, true, tc.categories, tc.separator)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, affix.ErrInvalidFormatter)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.AffixFormatter{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.kind, actual.Kind)
			assert.Equal(tt, tc.fname, actual.Name)
			assert.Equal(tt, tc.expected, actual.Description)
			assert.True(tt, actual.Abbreviate)
			assert.Equal(tt, optioner.OfSlice(tc.categories), actual.Categories)
			assert.Equal(tt, tc.separator, actual.Separator)
		})
	}

	assert.Panics(t, func() { affix.MustNewAffixFormatter(affix.KindPrefix, "", "", false, nil, " ") })
}

func Test_AffixFormatter_Format(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	other := affix.MustNewPrefixCategory("Other", "")
	generational := affix.MustNewSuffixCategory("Generational", "")

	a := affix.MustNewPrefix("Alpha", []string{"A.", "Al"}, "", common)
	b := affix.MustNewPrefix("Bravo", nil, "", common)
	c := affix.MustNewPrefix("Charlie", []string{"C."}, "", other)
	jr := affix.MustNewSuffix("Junior", []string{"Jr."}, "", generational)
	sr := affix.MustNewSuffix("Senior", []string{"Sr."}, "", generational)

	tcs := []struct {
		name       string
		kind       affix.Kind
		abbreviate bool
		categories []affix.AffixCategory
		separator  string
		input      []affix.FormattableAffix
		expected   string
	}{
		{name: "names", kind: affix.KindPrefix, separator: " ", input: []affix.FormattableAffix{a, b, c}, expected: "Alpha Bravo Charlie"},
		{name: "primary abbreviations", kind: affix.KindPrefix, abbreviate: true, separator: " ", input: []affix.FormattableAffix{a, b, c}, expected: "A. Bravo C."},
		{name: "keeps input order", kind: affix.KindPrefix, separator: ", ", input: []affix.FormattableAffix{c, a}, expected: "Charlie, Alpha"},
		{name: "filters by category", kind: affix.KindPrefix, abbreviate: true, categories: []affix.AffixCategory{common}, separator: " ", input: []affix.FormattableAffix{a, b, c}, expected: "A. Bravo"},
		{name: "several categories", kind: affix.KindPrefix, categories: []affix.AffixCategory{other, common}, separator: " ", input: []affix.FormattableAffix{a, c}, expected: "Alpha Charlie"},
		{name: "nothing kept", kind: affix.KindPrefix, categories: []affix.AffixCategory{other}, separator: " ", input: []affix.FormattableAffix{a, b}, expected: ""},
		{name: "empty input", kind: affix.KindPrefix, separator: " ", expected: ""},
		{name: "suffixes", kind: affix.KindSuffix, abbreviate: true, separator: " ", input: []affix.FormattableAffix{jr, sr}, expected: "Jr. Sr."},
		{name: "suffixes filtered", kind: affix.KindSuffix, categories: []affix.AffixCategory{generational}, separator: ", ", input: []affix.FormattableAffix{sr}, expected: "Senior"},
		{name: "skips suffixes on a prefix formatter", kind: affix.KindPrefix, separator: " ", input: []affix.FormattableAffix{a, jr, b}, expected: "Alpha Bravo"},
		{name: "skips prefixes on a suffix formatter", kind: affix.KindSuffix, separator: " ", input: []affix.FormattableAffix{a, jr}, expected: "Junior"},
		{name: "skips nil", kind: affix.KindPrefix, separator: " ", input: []affix.FormattableAffix{nil, a}, expected: "Alpha"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			formatter := affix.MustNewAffixFormatter(tc.kind, "Test", "", tc.abbreviate, tc.categories, tc.separator)
			assert.Equal(tt, tc.expected, formatter.Format(tc.input))
		})
	}
}

func Test_AffixFormatter_Format_matches_by_id(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	sameName := affix.MustNewPrefixCategory("Common", "")
	formatter := affix.MustNewAffixFormatter(affix.KindPrefix, "Test", "", false, []affix.AffixCategory{common}, " ")

	input := []affix.FormattableAffix{
		affix.MustNewPrefix("Alpha", nil, "", common),
		affix.MustNewPrefix("Bravo", nil, "", sameName),
	}

	assert.Equal(t, "Alpha", formatter.Format(input))
}

func Test_AffixFormatter_ParsePattern(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	degree := affix.MustNewPrefixCategory("Academic Degree", "")
	twin := affix.MustNewPrefixCategory("COMMON", "")
	suffixCommon := affix.MustNewSuffixCategory("Common", "")
	generational := affix.MustNewSuffixCategory("Generational", "")
	all := []affix.AffixCategory{common, degree, suffixCommon, generational}

	prefixes := affix.MustNewAffixFormatter(affix.KindPrefix, "Prefixes", "", false, nil, " ")
	suffixes := affix.MustNewAffixFormatter(affix.KindSuffix, "Suffixes", "", false, nil, " ")

	tcs := []struct {
		name       string
		formatter  affix.AffixFormatter
		pattern    string
		categories []affix.AffixCategory
		abbreviate bool
		expected   optioner.Option[[]affix.AffixCategory]
		errs       []error
	}{
		{name: "kind only", formatter: prefixes, pattern: "{prefix}", categories: all, expected: optioner.None[[]affix.AffixCategory]()},
		{name: "abbreviate", formatter: prefixes, pattern: "{prefix.abbr}", categories: all, abbreviate: true, expected: optioner.None[[]affix.AffixCategory]()},
		{name: "one category ignoring case", formatter: prefixes, pattern: "{prefix.abbr:common}", categories: all, abbreviate: true, expected: optioner.Some([]affix.AffixCategory{common})},
		{name: "several categories in pattern order", formatter: prefixes, pattern: "{prefix:academic degree, Common}", categories: all, expected: optioner.Some([]affix.AffixCategory{degree, common})},
		{name: "suffix pattern", formatter: suffixes, pattern: "{suffix.abbr:generational,common}", categories: all, abbreviate: true, expected: optioner.Some([]affix.AffixCategory{generational, suffixCommon})},
		{name: "same name in the other kind is not ambiguous", formatter: suffixes, pattern: "{suffix:Common}", categories: all, expected: optioner.Some([]affix.AffixCategory{suffixCommon})},
		{name: "no match", formatter: prefixes, pattern: "prefix", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "text around", formatter: prefixes, pattern: "x{prefix}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "empty list", formatter: prefixes, pattern: "{prefix:}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "unknown flag", formatter: prefixes, pattern: "{prefix.long}", categories: all, errs: []error{affix.ErrInvalidPattern}},
		{name: "wrong kind", formatter: prefixes, pattern: "{suffix.abbr}", categories: all, errs: []error{affix.ErrPatternKind}},
		{name: "wrong kind on a suffix formatter", formatter: suffixes, pattern: "{prefix}", categories: all, errs: []error{affix.ErrPatternKind}},
		{name: "empty name", formatter: prefixes, pattern: "{prefix:common, }", categories: all, errs: []error{affix.ErrPatternCategory}},
		{name: "unknown name", formatter: prefixes, pattern: "{prefix:honorific}", categories: all, errs: []error{affix.ErrPatternCategory}},
		{name: "category of the other kind is unknown", formatter: prefixes, pattern: "{prefix:generational}", categories: all, errs: []error{affix.ErrPatternCategory}},
		{name: "ambiguous name", formatter: prefixes, pattern: "{prefix:common}", categories: []affix.AffixCategory{common, twin}, errs: []error{affix.ErrPatternCategory}},
		{name: "repeated name", formatter: prefixes, pattern: "{prefix:common,COMMON}", categories: all, errs: []error{affix.ErrPatternCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			abbreviate, actual, err := tc.formatter.ParsePattern(tc.pattern, tc.categories)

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

func Test_AffixFormatter_Pattern(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	degree := affix.MustNewPrefixCategory("Academic Degree", "")
	generational := affix.MustNewSuffixCategory("Generational", "")
	all := []affix.AffixCategory{common, degree, generational}

	tcs := []struct {
		name       string
		kind       affix.Kind
		abbreviate bool
		categories []affix.AffixCategory
		expected   string
	}{
		{name: "kind only", kind: affix.KindPrefix, expected: "{prefix}"},
		{name: "abbreviate", kind: affix.KindPrefix, abbreviate: true, expected: "{prefix.abbr}"},
		{name: "categories", kind: affix.KindPrefix, abbreviate: true, categories: []affix.AffixCategory{common, degree}, expected: "{prefix.abbr:Common,Academic Degree}"},
		{name: "suffix", kind: affix.KindSuffix, categories: []affix.AffixCategory{generational}, expected: "{suffix:Generational}"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			formatter := affix.MustNewAffixFormatter(tc.kind, "Test", "", tc.abbreviate, tc.categories, " ")
			actual := formatter.Pattern()
			assert.Equal(tt, tc.expected, actual)

			abbreviate, categories, err := formatter.ParsePattern(actual, all)
			assert.NoError(tt, err)
			assert.Equal(tt, formatter.Abbreviate, abbreviate)
			assert.Equal(tt, formatter.Categories, categories)
		})
	}
}

func Test_AffixFormatter_JSON(t *testing.T) {
	const rawId = "b12e7628-35b0-4ae5-b2d9-0f34f4828229"
	const rawCategoryId = "0b6f1c9e-2d4a-4f3b-9c8e-7a5d3e1f2b4c"

	prefixCategory := affix.PrefixCategory{Id: id.MustParse(rawCategoryId), Name: "Common"}
	suffixCategory := affix.SuffixCategory{Id: id.MustParse(rawCategoryId), Name: "Generational"}

	tcs := []struct {
		name     string
		input    affix.AffixFormatter
		expected string
	}{
		{
			name:     "absent fields are omitted",
			input:    affix.AffixFormatter{Id: id.MustParse(rawId), Kind: affix.KindPrefix, Name: "All", Separator: " "},
			expected: `{"id":"` + rawId + `","kind":"prefix","name":"All","abbreviate":false,"separator":" "}`,
		},
		{
			name: "prefix with all fields",
			input: affix.AffixFormatter{
				Id:          id.MustParse(rawId),
				Kind:        affix.KindPrefix,
				Name:        "Common",
				Description: optioner.Some(description.Description("Common prefixes")),
				Abbreviate:  true,
				Categories:  optioner.Some([]affix.AffixCategory{prefixCategory}),
				Separator:   " ",
			},
			expected: `{"id":"` + rawId + `","kind":"prefix","name":"Common","description":"Common prefixes","abbreviate":true,` +
				`"categories":[{"id":"` + rawCategoryId + `","name":"Common"}],"separator":" "}`,
		},
		{
			name: "suffix categories decode as suffix categories",
			input: affix.AffixFormatter{
				Id:         id.MustParse(rawId),
				Kind:       affix.KindSuffix,
				Name:       "Generational",
				Categories: optioner.Some([]affix.AffixCategory{suffixCategory}),
				Separator:  ", ",
			},
			expected: `{"id":"` + rawId + `","kind":"suffix","name":"Generational","abbreviate":false,` +
				`"categories":[{"id":"` + rawCategoryId + `","name":"Generational"}],"separator":", "}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual affix.AffixFormatter
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_AffixFormatter_UnmarshalJSON_invalid(t *testing.T) {
	const rawId = `"b12e7628-35b0-4ae5-b2d9-0f34f4828229"`
	const base = `"id":` + rawId + `,"kind":"prefix","name":"All","separator":" "`
	start := affix.MustNewAffixFormatter(affix.KindPrefix, "Start", "", false, nil, " ")

	tcs := []struct {
		name  string
		input string
		errs  []error
	}{
		{name: "missing kind", input: `{"id":` + rawId + `,"name":"All","separator":" "}`, errs: []error{affix.ErrKind}},
		{name: "unknown kind", input: `{"id":` + rawId + `,"kind":"infix","name":"All","separator":" "}`, errs: []error{affix.ErrKind}},
		{name: "unknown kind with categories", input: `{"id":` + rawId + `,"kind":"infix","name":"All","separator":" ","categories":[{"id":` + rawId + `,"name":"A"}]}`, errs: []error{affix.ErrKind, affix.ErrCategories}},
		{name: "missing name", input: `{"id":` + rawId + `,"kind":"prefix","separator":" "}`, errs: []error{affix.ErrName}},
		{name: "missing separator", input: `{"id":` + rawId + `,"kind":"prefix","name":"All"}`, errs: []error{affix.ErrSeparator}},
		{name: "empty description", input: `{` + base + `,"description":""}`, errs: []error{description.ErrInvalid}},
		{name: "empty categories", input: `{` + base + `,"categories":[]}`, errs: []error{affix.ErrCategories}},
		{name: "invalid category", input: `{` + base + `,"categories":[{"id":` + rawId + `,"name":""}]}`, errs: []error{affix.ErrInvalidPrefixCategory}},
		{name: "repeated category", input: `{` + base + `,"categories":[{"id":` + rawId + `,"name":"A"},{"id":` + rawId + `,"name":"A"}]}`, errs: []error{affix.ErrCategories}},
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
}

func Test_AffixFormatter_UnmarshalJSON_null(t *testing.T) {
	expected := affix.MustNewAffixFormatter(affix.KindPrefix, "All", "", false, nil, " ")
	actual := expected

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual)
}
