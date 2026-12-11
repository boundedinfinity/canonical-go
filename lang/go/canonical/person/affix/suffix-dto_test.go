package affix_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_Suffix_ToDto(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")
	model := affix.MustNewSuffix("Junior", []string{"Jr."}, "A son with his father's name.", category)

	assert.Equal(t, affix.SuffixDto{
		Id:            model.Id,
		Name:          "Junior",
		Abbreviations: optioner.Some([]string{"Jr."}),
		Description:   optioner.Some(description.Description("A son with his father's name.")),
		Category:      category.Id,
	}, model.ToDto())
}

func Test_SuffixDto_Validate(t *testing.T) {
	valid := affix.MustNewSuffix("Junior", []string{"Jr."}, "", affix.MustNewSuffixCategory("Generational", "")).ToDto()

	modify := func(fn func(*affix.SuffixDto)) affix.SuffixDto {
		d := valid
		fn(&d)
		return d
	}

	tcs := []struct {
		name  string
		input affix.SuffixDto
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "nil category id is valid", input: modify(func(d *affix.SuffixDto) { d.Category = id.Zero() })},
		{name: "name empty", input: modify(func(d *affix.SuffixDto) { d.Name = "" }), errs: []error{affix.ErrName}},
		{name: "abbreviation too long", input: modify(func(d *affix.SuffixDto) { d.Abbreviations = optioner.Some([]string{strings.Repeat("a", 11)}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation repeated", input: modify(func(d *affix.SuffixDto) { d.Abbreviations = optioner.Some([]string{"Jr.", "Jr."}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "description empty", input: modify(func(d *affix.SuffixDto) { d.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription}},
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

func Test_SuffixDto_ToModel(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")
	invalidCategory := affix.SuffixCategory{Id: id.Random()}
	errNotFound := errors.New("not found")

	categories := resolve.Func[id.ID, affix.SuffixCategory](func(i id.ID) (affix.SuffixCategory, error) {
		switch i {
		case category.Id:
			return category, nil
		case invalidCategory.Id:
			return invalidCategory, nil
		}

		return affix.SuffixCategory{}, errNotFound
	})

	model := affix.MustNewSuffix("Junior", []string{"Jr."}, "", category)

	withCategory := func(c id.ID) affix.SuffixDto {
		d := model.ToDto()
		d.Category = c
		return d
	}

	tcs := []struct {
		name     string
		input    affix.SuffixDto
		expected affix.Suffix
		errs     []error
	}{
		{name: "round trip", input: model.ToDto(), expected: model},
		{name: "invalid dto", input: affix.SuffixDto{}, errs: []error{affix.ErrInvalidSuffix, affix.ErrName}},
		{name: "unknown category", input: withCategory(id.Random()), errs: []error{resolve.ErrResolve, errNotFound}},
		{name: "invalid resolved category", input: withCategory(invalidCategory.Id), errs: []error{affix.ErrInvalidSuffix, affix.ErrCategory, affix.ErrInvalidSuffixCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.input.ToModel(categories)

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.Suffix{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_SuffixDto_JSON(t *testing.T) {
	category := affix.MustNewSuffixCategory("Generational", "")
	dto := affix.MustNewSuffix("Junior", []string{"Jr."}, "", category).ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"category":"`+category.Id.String()+`"`)

	var actual affix.SuffixDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":""}`), &actual), affix.ErrName)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
