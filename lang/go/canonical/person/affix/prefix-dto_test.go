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

func Test_Prefix_ToDto(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")
	model := affix.MustNewPrefix("Mister", []string{"Mr."}, "A title for a man.", category)

	assert.Equal(t, affix.PrefixDto{
		Id:            model.Id,
		Name:          "Mister",
		Abbreviations: optioner.Some([]string{"Mr."}),
		Description:   optioner.Some(description.Description("A title for a man.")),
		Category:      category.Id,
	}, model.ToDto())
}

func Test_PrefixDto_Validate(t *testing.T) {
	valid := affix.MustNewPrefix("Mister", []string{"Mr."}, "", affix.MustNewPrefixCategory("Common", "")).ToDto()

	modify := func(fn func(*affix.PrefixDto)) affix.PrefixDto {
		d := valid
		fn(&d)
		return d
	}

	tcs := []struct {
		name  string
		input affix.PrefixDto
		errs  []error
	}{
		{name: "valid", input: valid},
		{name: "nil category id is valid", input: modify(func(d *affix.PrefixDto) { d.Category = id.Zero() })},
		{name: "name empty", input: modify(func(d *affix.PrefixDto) { d.Name = "" }), errs: []error{affix.ErrName}},
		{name: "abbreviation too long", input: modify(func(d *affix.PrefixDto) { d.Abbreviations = optioner.Some([]string{strings.Repeat("a", 11)}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "abbreviation repeated", input: modify(func(d *affix.PrefixDto) { d.Abbreviations = optioner.Some([]string{"Mr.", "Mr."}) }), errs: []error{affix.ErrAbbreviations}},
		{name: "description empty", input: modify(func(d *affix.PrefixDto) { d.Description = optioner.Some(description.Description("")) }), errs: []error{affix.ErrDescription}},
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

func Test_PrefixDto_ToModel(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")
	invalidCategory := affix.PrefixCategory{Id: id.Random()}
	errNotFound := errors.New("not found")

	categories := resolve.Func[id.ID, affix.PrefixCategory](func(i id.ID) (affix.PrefixCategory, error) {
		switch i {
		case category.Id:
			return category, nil
		case invalidCategory.Id:
			return invalidCategory, nil
		}

		return affix.PrefixCategory{}, errNotFound
	})

	model := affix.MustNewPrefix("Mister", []string{"Mr."}, "", category)

	withCategory := func(c id.ID) affix.PrefixDto {
		d := model.ToDto()
		d.Category = c
		return d
	}

	tcs := []struct {
		name     string
		input    affix.PrefixDto
		expected affix.Prefix
		errs     []error
	}{
		{name: "round trip", input: model.ToDto(), expected: model},
		{name: "invalid dto", input: affix.PrefixDto{}, errs: []error{affix.ErrInvalidPrefix, affix.ErrName}},
		{name: "unknown category", input: withCategory(id.Random()), errs: []error{resolve.ErrResolve, errNotFound}},
		{name: "invalid resolved category", input: withCategory(invalidCategory.Id), errs: []error{affix.ErrInvalidPrefix, affix.ErrCategory, affix.ErrInvalidPrefixCategory}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.input.ToModel(categories)

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, affix.Prefix{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_PrefixDto_JSON(t *testing.T) {
	category := affix.MustNewPrefixCategory("Common", "")
	dto := affix.MustNewPrefix("Mister", []string{"Mr."}, "", category).ToDto()

	data, err := json.Marshal(dto)
	assert.NoError(t, err)
	assert.Contains(t, string(data), `"category":"`+category.Id.String()+`"`)

	var actual affix.PrefixDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, dto, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"name":""}`), &actual), affix.ErrName)
	assert.Equal(t, dto, actual, "unchanged on error")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, dto, actual)
}
