package affix_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_AffixFormatter_ToDto(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	model := affix.MustNewAffixFormatter(affix.KindPrefix, "Common", "Common prefixes", true, []affix.AffixCategory{common}, " ")

	dto := model.ToDto()

	assert.Equal(t, affix.AffixFormatterDto{
		Id:          model.Id,
		Kind:        affix.KindPrefix,
		Name:        "Common",
		Description: optioner.Some(description.Description("Common prefixes")),
		Abbreviate:  true,
		Categories:  optioner.Some([]id.ID{common.Id}),
		Separator:   " ",
	}, dto)

	unfiltered := affix.MustNewAffixFormatter(affix.KindSuffix, "All", "", false, nil, " ")
	assert.Equal(t, optioner.None[[]id.ID](), unfiltered.ToDto().Categories)
}

func Test_AffixFormatterDto_Validate(t *testing.T) {
	valid := affix.MustNewAffixFormatter(affix.KindPrefix, "All", "", false, nil, " ").ToDto()
	categoryId := id.Random()

	modify := func(fn func(*affix.AffixFormatterDto)) affix.AffixFormatterDto {
		d := valid
		fn(&d)
		return d
	}

	tcs := []struct {
		name  string
		input affix.AffixFormatterDto
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "with categories", input: modify(func(d *affix.AffixFormatterDto) { d.Categories = optioner.Some([]id.ID{categoryId}) })},
		{name: "kind invalid", input: modify(func(d *affix.AffixFormatterDto) { d.Kind = "infix" }), errs: []error{affix.ErrKind}},
		{name: "name empty", input: modify(func(d *affix.AffixFormatterDto) { d.Name = "" }), errs: []error{affix.ErrName}},
		{name: "description empty", input: modify(func(d *affix.AffixFormatterDto) { d.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription}},
		{name: "categories empty", input: modify(func(d *affix.AffixFormatterDto) { d.Categories = optioner.Some([]id.ID{}) }), errs: []error{affix.ErrCategories}},
		{name: "category repeated", input: modify(func(d *affix.AffixFormatterDto) { d.Categories = optioner.Some([]id.ID{categoryId, categoryId}) }), errs: []error{affix.ErrCategories}},
		{name: "separator empty", input: modify(func(d *affix.AffixFormatterDto) { d.Separator = "" }), errs: []error{affix.ErrSeparator}},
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

func Test_AffixFormatterDto_ToModel(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	generational := affix.MustNewSuffixCategory("Generational", "")
	invalidCategory := affix.PrefixCategory{Id: id.Random()}
	errNotFound := errors.New("not found")

	categories := resolve.Func[id.ID, affix.AffixCategory](func(i id.ID) (affix.AffixCategory, error) {
		switch i {
		case common.Id:
			return common, nil
		case generational.Id:
			return generational, nil
		case invalidCategory.Id:
			return invalidCategory, nil
		}

		return nil, errNotFound
	})

	prefixes := affix.MustNewAffixFormatter(affix.KindPrefix, "Common", "", true, []affix.AffixCategory{common}, " ")
	suffixes := affix.MustNewAffixFormatter(affix.KindSuffix, "Generational", "", true, []affix.AffixCategory{generational}, " ")
	unfiltered := affix.MustNewAffixFormatter(affix.KindPrefix, "All", "", false, nil, " ")

	withCategories := func(model affix.AffixFormatter, ids ...id.ID) affix.AffixFormatterDto {
		d := model.ToDto()
		d.Categories = optioner.Some(ids)
		return d
	}

	tcs := []struct {
		name       string
		input      affix.AffixFormatterDto
		categories resolve.Resolver[id.ID, affix.AffixCategory]
		expected   affix.AffixFormatter
		errs       []error
	}{
		{name: "prefix round trip", input: prefixes.ToDto(), categories: categories, expected: prefixes},
		{name: "suffix round trip", input: suffixes.ToDto(), categories: categories, expected: suffixes},
		{name: "no categories needs no resolver", input: unfiltered.ToDto(), expected: unfiltered},
		{
			name:       "invalid dto",
			input:      affix.AffixFormatterDto{Id: id.Random(), Categories: optioner.Some([]id.ID{})},
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrKind, affix.ErrName, affix.ErrSeparator, affix.ErrCategories},
		},
		{
			name:       "unknown category",
			input:      withCategories(prefixes, id.Random()),
			categories: categories,
			errs:       []error{resolve.ErrResolve, errNotFound},
		},
		{
			name:       "invalid resolved category",
			input:      withCategories(prefixes, invalidCategory.Id),
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrCategories, affix.ErrInvalidPrefixCategory},
		},
		{
			name:       "resolved category of the wrong kind",
			input:      withCategories(prefixes, generational.Id),
			categories: categories,
			errs:       []error{affix.ErrInvalidFormatter, affix.ErrCategoryKind},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.input.ToModel(tc.categories)

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.AffixFormatter{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_AffixFormatterDto_JSON(t *testing.T) {
	common := affix.MustNewPrefixCategory("Common", "")
	model := affix.MustNewAffixFormatter(affix.KindPrefix, "Common", "", true, []affix.AffixCategory{common}, " ")
	dto := model.ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"kind":"prefix"`)
	assert.Contains(t, string(data), `"categories":["`+common.Id.String()+`"]`)

	var actual affix.AffixFormatterDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	invalid := dto
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"kind":"prefix","separator":" "}`), &invalid), affix.ErrName)
	assert.Equal(t, dto, invalid, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
