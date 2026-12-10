package name_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func formattedName() name.Name {
	return name.MustNew(nil, "Given1", []string{"Middle1"}, "Family1", nil, nil)
}

func Test_NameFormatter_Validate(t *testing.T) {
	valid := func(fn func(*name.NameFormatter)) name.NameFormatter {
		f := name.NameFormatter{Id: id.MustParse(testId), Name: "Western", Pattern: "{given} {family}"}
		fn(&f)
		return f
	}

	tcs := []struct {
		name  string
		input name.NameFormatter
		errs  []error
	}{
		{name: "required only", input: valid(func(*name.NameFormatter) {})},
		{name: "all fields", input: valid(func(f *name.NameFormatter) { f.Description = optioner.Some(description.Description("Western order.")) })},
		{name: "name max counts runes", input: valid(func(f *name.NameFormatter) { f.Name = strings.Repeat("é", 30) })},
		{name: "name empty", input: valid(func(f *name.NameFormatter) { f.Name = "" }), errs: []error{name.ErrName}},
		{name: "name too long", input: valid(func(f *name.NameFormatter) { f.Name = strings.Repeat("a", 31) }), errs: []error{name.ErrName}},
		{name: "description empty", input: valid(func(f *name.NameFormatter) { f.Description = optioner.Some(description.Description("")) }), errs: []error{name.ErrDescription, description.ErrInvalid}},
		{name: "pattern empty", input: valid(func(f *name.NameFormatter) { f.Pattern = "" }), errs: []error{name.ErrPattern}},
		{name: "pattern too long", input: valid(func(f *name.NameFormatter) { f.Pattern = "{family}" + strings.Repeat("x", 200) }), errs: []error{name.ErrPattern}},
		{name: "pattern unknown part", input: valid(func(f *name.NameFormatter) { f.Pattern = "{first}" }), errs: []error{name.ErrPattern}},
		{name: "pattern unknown control", input: valid(func(f *name.NameFormatter) { f.Pattern = "{given:nope}" }), errs: []error{name.ErrPattern}},
		{name: "pattern control with argument", input: valid(func(f *name.NameFormatter) { f.Pattern = "{given:lower[2]}" }), errs: []error{name.ErrPattern}},
		{name: "pattern truncate without argument", input: valid(func(f *name.NameFormatter) { f.Pattern = "{given:truncate}" }), errs: []error{name.ErrPattern}},
		{name: "pattern all with count", input: valid(func(f *name.NameFormatter) { f.Pattern = "{all[1]}" }), errs: []error{name.ErrPattern}},
		{name: "pattern two all", input: valid(func(f *name.NameFormatter) { f.Pattern = "{all}{all}" }), errs: []error{name.ErrPattern}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrInvalidNameFormatter)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_NameFormatter_Format(t *testing.T) {
	tcs := []struct {
		name     string
		pattern  string
		input    name.Name
		expected string
	}{
		{name: "given and family", pattern: "{given} {family}", input: formattedName(), expected: "Given1 Family1"},
		{name: "all parts", pattern: "{given} {middle} {family}", input: formattedName(), expected: "Given1 Middle1 Family1"},
		{name: "family first", pattern: "{family} {given}", input: formattedName(), expected: "Family1 Given1"},
		{name: "absent middle collapses", pattern: "{given} {middle} {family}", input: name.MustNew(nil, "Given1", nil, "Family1", nil, nil), expected: "Given1 Family1"},
		{name: "all removes every part", pattern: "{all}{given} {family}", input: formattedName(), expected: "Given1 Family1"},
		{name: "first given word", pattern: "{given[1]}", input: name.MustNew(nil, "Mary Jane", nil, "Smith", nil, nil), expected: "Mary"},
		{name: "last family word", pattern: "{family[-1]}", input: name.MustNew(nil, "Mary", nil, "García Márquez", nil, nil), expected: "Márquez"},
		{name: "lower", pattern: "{given:lower}", input: formattedName(), expected: "given1"},
		{name: "upper", pattern: "{given:upper}", input: formattedName(), expected: "GIVEN1"},
		{name: "title", pattern: "{given:title}", input: name.MustNew(nil, "mary-jane", nil, "o'neil", nil, nil), expected: "Mary-Jane"},
		{name: "truncate counts runes", pattern: "{given:truncate[3]}", input: name.MustNew(nil, "éééé", nil, "x", nil, nil), expected: "ééé"},
		{name: "normalize", pattern: "{given:normalize[10],lower}", input: name.MustNew(nil, "José", nil, "Núñez", nil, nil), expected: "jose"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			formatter := name.MustNewNameFormatter("Test", "", tc.pattern)
			actual, err := formatter.Format(tc.input)
			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_NewEmailFormatter(t *testing.T) {
	formatter, err := name.NewEmailFormatter("example.com", 10)
	assert.NoError(t, err)
	assert.Equal(t, name.EmailFormatterName, formatter.Name)
	assert.Equal(t, "{given[1]:normalize[10],lower}.{family[-1]:normalize[10],lower}@example.com", formatter.Pattern)

	actual, err := formatter.Format(formattedName())
	assert.NoError(t, err)
	assert.Equal(t, "given1.family1@example.com", actual)

	noTruncate, err := name.NewEmailFormatter("example.com", 0)
	assert.NoError(t, err)
	actual, err = noTruncate.Format(formattedName())
	assert.NoError(t, err)
	assert.Equal(t, "given1.family1@example.com", actual)

	_, err = name.NewEmailFormatter("example.com", -1)
	assert.ErrorIs(t, err, name.ErrPattern)
}

func Test_NameFormatter_JSON(t *testing.T) {
	actual := name.NameFormatter{
		Id:          id.MustParse(testId),
		Name:        "Western",
		Description: optioner.Some(description.Description("Western order.")),
		Pattern:     "{given} {family}",
	}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"`+testId+`","name":"Western","description":"Western order.","pattern":"{given} {family}"}`, string(raw))

	var decoded name.NameFormatter
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","name":"Western","pattern":"{nope}"}`), &decoded), name.ErrPattern)
}
