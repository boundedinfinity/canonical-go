package name_test

import (
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_NameDto_Validate(t *testing.T) {
	prefix := testPrefix()
	suffix := testSuffix()
	l := testLabel()

	valid := func(fn func(*name.NameDto)) name.NameDto {
		dto := name.NameDto{Id: id.MustParse(testId), GivenName: optioner.Some("Mary")}
		fn(&dto)
		return dto
	}

	tcs := []struct {
		name  string
		input name.NameDto
		errs  []error
	}{
		{name: "given only", input: valid(func(*name.NameDto) {})},
		{name: "family only", input: valid(func(d *name.NameDto) { d.GivenName = optioner.None[string](); d.FamilyName = optioner.Some("Smith") })},
		{name: "all fields", input: valid(func(d *name.NameDto) {
			d.Prefixes = optioner.Some([]id.ID{prefix.Id})
			d.MiddleNames = optioner.Some([]string{"Jane"})
			d.FamilyName = optioner.Some("Smith")
			d.Suffixes = optioner.Some([]id.ID{suffix.Id})
			d.Labels = optioner.Some([]id.ID{l.Id})
		})},
		{name: "neither given nor family", input: valid(func(d *name.NameDto) { d.GivenName = optioner.None[string]() }), errs: []error{name.ErrRequired}},
		{name: "given too long", input: valid(func(d *name.NameDto) { d.GivenName = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{name.ErrGivenName}},
		{name: "middle names empty", input: valid(func(d *name.NameDto) { d.MiddleNames = optioner.Some([]string{}) }), errs: []error{name.ErrMiddleNames}},
		{name: "prefixes empty", input: valid(func(d *name.NameDto) { d.Prefixes = optioner.Some([]id.ID{}) }), errs: []error{name.ErrPrefixes}},
		{name: "prefix id repeated", input: valid(func(d *name.NameDto) { d.Prefixes = optioner.Some([]id.ID{prefix.Id, prefix.Id}) }), errs: []error{name.ErrPrefixes}},
		{name: "prefix id zero is valid", input: valid(func(d *name.NameDto) { d.Prefixes = optioner.Some([]id.ID{id.Zero()}) })},
		{name: "labels empty", input: valid(func(d *name.NameDto) { d.Labels = optioner.Some([]id.ID{}) }), errs: []error{name.ErrLabels}},
		{name: "label id repeated", input: valid(func(d *name.NameDto) { d.Labels = optioner.Some([]id.ID{l.Id, l.Id}) }), errs: []error{name.ErrLabels}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NameDto_ToModel(t *testing.T) {
	prefix := testPrefix()
	suffix := testSuffix()
	l := testLabel()

	dto := name.NameDto{
		Id:          id.MustParse(testId),
		Prefixes:    optioner.Some([]id.ID{prefix.Id}),
		GivenName:   optioner.Some("Mary"),
		MiddleNames: optioner.Some([]string{"Jane"}),
		FamilyName:  optioner.Some("Smith"),
		Suffixes:    optioner.Some([]id.ID{suffix.Id}),
		Labels:      optioner.Some([]id.ID{l.Id}),
	}

	prefixes := resolve.Func[id.ID, affix.Prefix](func(key id.ID) (affix.Prefix, error) {
		if key == prefix.Id {
			return prefix, nil
		}
		return affix.Prefix{}, errors.New("missing prefix")
	})
	suffixes := resolve.Func[id.ID, affix.Suffix](func(key id.ID) (affix.Suffix, error) {
		return suffix, nil
	})
	labels := resolve.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) {
		return l, nil
	})

	actual, err := dto.ToModel(prefixes, suffixes, labels)
	assert.NoError(t, err)
	assert.Equal(t, dto.Id, actual.Id)
	assert.Equal(t, optioner.Some([]affix.Prefix{prefix}), actual.Prefixes)
	assert.Equal(t, optioner.Some([]affix.Suffix{suffix}), actual.Suffixes)
	assert.Equal(t, optioner.Some([]label.Label{l}), actual.Labels)
	assert.Equal(t, dto, actual.ToDto())

	missing := dto
	missing.Prefixes = optioner.Some([]id.ID{id.Random()})
	_, err = missing.ToModel(prefixes, suffixes, labels)
	assert.ErrorIs(t, err, resolve.ErrResolve)

	// A resolver that is not needed may be nil.
	bare := name.NameDto{Id: id.MustParse(testId), GivenName: optioner.Some("Mary")}
	resolved, err := bare.ToModel(nil, nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, optioner.None[[]affix.Prefix](), resolved.Prefixes)
}

func Test_CategorizedNameDto_ToModel(t *testing.T) {
	category := name.MustNewNameCategory("Legal", "")
	n := name.MustNew(nil, "Mary", nil, "Smith", nil, nil)
	dto := name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}.ToDto()

	names := resolve.Func[id.ID, name.Name](func(key id.ID) (name.Name, error) { return n, nil })
	categories := resolve.Func[id.ID, name.NameCategory](func(key id.ID) (name.NameCategory, error) { return category, nil })

	actual, err := dto.ToModel(names, categories)
	assert.NoError(t, err)
	assert.Equal(t, n, actual.Name)
	assert.Equal(t, category, actual.Category)

	_, err = dto.ToModel(nil, categories)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}
