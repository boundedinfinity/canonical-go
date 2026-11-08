package affix_test

import (
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/affix"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_AffixFormatter_Validate(t *testing.T) {
	validId := id.MustParse("b12e7628-35b0-4ae5-b2d9-0f34f4828229")
	valid := func(fn func(*affix.AffixFormatter)) affix.AffixFormatter {
		f := affix.AffixFormatter{Id: validId, Name: "Common", Separator: " "}
		fn(&f)
		return f
	}

	tcs := []struct {
		name  string
		input affix.AffixFormatter
		errs  []error
	}{
		{name: "required only", input: valid(func(*affix.AffixFormatter) {})},
		{name: "all fields", input: valid(func(f *affix.AffixFormatter) {
			f.Description = optioner.Some("Common prefixes")
			f.Abbreviate = true
		})},
		{name: "name max counts runes", input: valid(func(f *affix.AffixFormatter) { f.Name = strings.Repeat("é", 30) })},
		{name: "description max", input: valid(func(f *affix.AffixFormatter) { f.Description = optioner.Some(strings.Repeat("a", 500)) })},
		{name: "separator max", input: valid(func(f *affix.AffixFormatter) { f.Separator = strings.Repeat("-", 10) })},
		{name: "zero id", input: valid(func(f *affix.AffixFormatter) { f.Id = id.ID{} }), errs: []error{affix.ErrId}},
		{name: "name empty", input: valid(func(f *affix.AffixFormatter) { f.Name = "" }), errs: []error{affix.ErrName}},
		{name: "name too long", input: valid(func(f *affix.AffixFormatter) { f.Name = strings.Repeat("a", 31) }), errs: []error{affix.ErrName}},
		{name: "description too short", input: valid(func(f *affix.AffixFormatter) { f.Description = optioner.Some("a") }), errs: []error{affix.ErrDescription}},
		{name: "description too long", input: valid(func(f *affix.AffixFormatter) { f.Description = optioner.Some(strings.Repeat("a", 501)) }), errs: []error{affix.ErrDescription}},
		{name: "separator empty", input: valid(func(f *affix.AffixFormatter) { f.Separator = "" }), errs: []error{affix.ErrSeparator}},
		{name: "separator too long", input: valid(func(f *affix.AffixFormatter) { f.Separator = strings.Repeat("-", 11) }), errs: []error{affix.ErrSeparator}},
		{
			name:  "reports every failure",
			input: affix.AffixFormatter{Description: optioner.Some("a")},
			errs:  []error{affix.ErrId, affix.ErrName, affix.ErrDescription, affix.ErrSeparator},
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
