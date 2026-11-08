package name_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	westernPattern = "{first} {middle} {last}"
	easternPattern = "{last} {first} {middle}"
)

func testName(first, middle, last []string) name.Name {
	return name.Name{
		Id:     id.New(),
		First:  optioner.OfSlice(first),
		Middle: optioner.OfSlice(middle),
		Last:   optioner.OfSlice(last),
	}
}

func Test_NameFormatter_Validate(t *testing.T) {
	validId := id.MustParse("924ef6d6-3b99-4f6b-8d42-c8d269cb7e2c")
	formatter := func(pattern string) name.NameFormatter {
		return name.NameFormatter{Id: validId, Name: "Test", Pattern: pattern}
	}

	tcs := []struct {
		name  string
		input name.NameFormatter
		errs  []error
	}{
		{name: "western", input: formatter(westernPattern)},
		{name: "literal text only", input: formatter("no placeholders")},
		{name: "counts", input: formatter("{first[1]} {last[-1]} {middle[0]}")},
		{name: "every control", input: formatter("{first:lower,upper,title,truncate[3],normalize,normalize[0],normalize[4]}")},
		{name: "all with controls", input: formatter("{all:lower}{first}")},
		{name: "all fields", input: name.NameFormatter{Id: validId, Name: "Test", Description: optioner.Some("A test"), Pattern: westernPattern}},
		{name: "name max counts runes", input: name.NameFormatter{Id: validId, Name: strings.Repeat("é", 30), Pattern: westernPattern}},
		{name: "pattern max", input: formatter(strings.Repeat("a", 200))},
		{name: "zero id", input: name.NameFormatter{Name: "Test", Pattern: westernPattern}, errs: []error{name.ErrId}},
		{name: "name empty", input: name.NameFormatter{Id: validId, Pattern: westernPattern}, errs: []error{name.ErrName}},
		{name: "name too long", input: name.NameFormatter{Id: validId, Name: strings.Repeat("a", 31), Pattern: westernPattern}, errs: []error{name.ErrName}},
		{name: "description too short", input: name.NameFormatter{Id: validId, Name: "Test", Description: optioner.Some("a"), Pattern: westernPattern}, errs: []error{name.ErrDescription}},
		{name: "description too long", input: name.NameFormatter{Id: validId, Name: "Test", Description: optioner.Some(strings.Repeat("a", 501)), Pattern: westernPattern}, errs: []error{name.ErrDescription}},
		{name: "pattern empty", input: formatter(""), errs: []error{name.ErrPattern}},
		{name: "pattern too long", input: formatter(strings.Repeat("a", 201)), errs: []error{name.ErrPattern}},
		{name: "unknown part", input: formatter("{given}"), errs: []error{name.ErrPattern}},
		{name: "bad count", input: formatter("{first[x]}"), errs: []error{name.ErrPattern}},
		{name: "count too large", input: formatter("{first[99999999999999999999]}"), errs: []error{name.ErrPattern}},
		{name: "empty control list", input: formatter("{first:}"), errs: []error{name.ErrPattern}},
		{name: "empty control", input: formatter("{first:lower,}"), errs: []error{name.ErrPattern}},
		{name: "unknown control", input: formatter("{first:reverse}"), errs: []error{name.ErrPattern}},
		{name: "negative argument", input: formatter("{first:normalize[-1]}"), errs: []error{name.ErrPattern}},
		{name: "lower with argument", input: formatter("{first:lower[1]}"), errs: []error{name.ErrPattern}},
		{name: "upper with argument", input: formatter("{first:upper[1]}"), errs: []error{name.ErrPattern}},
		{name: "title with argument", input: formatter("{first:title[1]}"), errs: []error{name.ErrPattern}},
		{name: "truncate without argument", input: formatter("{first:truncate}"), errs: []error{name.ErrPattern}},
		{name: "truncate zero", input: formatter("{first:truncate[0]}"), errs: []error{name.ErrPattern}},
		{name: "all with count", input: formatter("{all[1]:lower}"), errs: []error{name.ErrPattern}},
		{name: "two all placeholders", input: formatter("{all:lower}{all:upper}{first}"), errs: []error{name.ErrPattern}},
		{
			name:  "reports every failure",
			input: name.NameFormatter{Description: optioner.Some("a"), Pattern: "{given}"},
			errs:  []error{name.ErrId, name.ErrName, name.ErrDescription, name.ErrPattern},
		},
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

// Test_NameFormatter_Format_examples covers the spec's Examples table.
func Test_NameFormatter_Format_examples(t *testing.T) {
	western := name.MustNewNameFormatter("Western", "", westernPattern)
	eastern := name.MustNewNameFormatter("Eastern", "", easternPattern)
	email := name.MustNewEmailFormatter("example.com", 10)

	given := []string{"Given1"}
	middle := []string{"Middle1"}
	family := []string{"Family1"}

	tcs := []struct {
		name      string
		formatter name.NameFormatter
		input     name.Name
		expected  string
	}{
		{name: "western", formatter: western, input: testName(given, nil, family), expected: "Given1 Family1"},
		{name: "western with middle", formatter: western, input: testName(given, middle, family), expected: "Given1 Middle1 Family1"},
		{name: "eastern", formatter: eastern, input: testName(given, nil, family), expected: "Family1 Given1"},
		{name: "eastern with middle", formatter: eastern, input: testName(given, middle, family), expected: "Family1 Given1 Middle1"},
		{name: "email", formatter: email, input: testName(given, nil, family), expected: "given1.family1@example.com"},
		{name: "email uses the last last name", formatter: email, input: testName(given, middle, []string{"Family1", "Family2"}), expected: "given1.family2@example.com"},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := tc.formatter.Format(tc.input)
			assert.NoError(tt, err)
			assert.Equal(tt, tc.expected, actual)
		})
	}
}

func Test_NameFormatter_Format(t *testing.T) {
	full := testName([]string{"Anna", "María"}, []string{"de", "la"}, []string{"Cruz", "Ñúñez", "Ortiz"})

	tcs := []struct {
		name     string
		pattern  string
		input    name.Name
		expected string
	}{
		{name: "joins elements with a space", pattern: "{first}", input: full, expected: "Anna María"},
		{name: "literal text is kept", pattern: "Dear {first[1]},", input: full, expected: "Dear Anna,"},
		{name: "first n", pattern: "{last[2]}", input: full, expected: "Cruz Ñúñez"},
		{name: "last n", pattern: "{last[-2]}", input: full, expected: "Ñúñez Ortiz"},
		{name: "count 0 is all", pattern: "{last[0]}", input: full, expected: "Cruz Ñúñez Ortiz"},
		{name: "count larger than the list", pattern: "{first[5]} {first[-5]}", input: full, expected: "Anna María Anna María"},
		{name: "absent part", pattern: "{first} {middle} {last}", input: testName([]string{"Ann"}, nil, []string{"Lee"}), expected: "Ann Lee"},
		{name: "only absent parts", pattern: "{middle}", input: testName([]string{"Ann"}, nil, nil), expected: ""},
		{name: "collapses and trims whitespace", pattern: "  {first[1]}\t\t{last[1]}  ", input: full, expected: "Anna Cruz"},
		{name: "lower", pattern: "{first:lower}", input: full, expected: "anna maría"},
		{name: "upper", pattern: "{first:upper}", input: full, expected: "ANNA MARÍA"},
		{name: "title", pattern: "{first:title}", input: testName([]string{"mary-jane", "o'NEIL"}, nil, nil), expected: "Mary-Jane O'Neil"},
		{name: "truncate counts runes", pattern: "{last[2]:truncate[2]}", input: full, expected: "Cr Ñú"},
		{name: "normalize removes diacritics", pattern: "{first[-1]:normalize}", input: full, expected: "Maria"},
		{name: "normalize truncates first", pattern: "{last[2]:normalize[3]}", input: full, expected: "Cru Nun"},
		{name: "controls apply in order", pattern: "{first[1]:upper,lower}", input: full, expected: "anna"},
		{name: "all is removed and applies first", pattern: "{all:upper}{first[1]} {last[1]:lower}", input: full, expected: "ANNA cruz"},
		{name: "all applies to placeholders before it", pattern: "{first[1]}{all:lower}", input: full, expected: "anna"},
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

func Test_NameFormatter_Format_does_not_change_input(t *testing.T) {
	input := testName([]string{"Ánna"}, nil, []string{"Cruz", "Ortiz"})
	formatter := name.MustNewNameFormatter("Test", "", "{first:normalize,upper} {last[-1]:truncate[1]}")

	actual, err := formatter.Format(input)
	require.NoError(t, err)
	assert.Equal(t, "ANNA O", actual)
	assert.Equal(t, []string{"Ánna"}, input.First.Get())
	assert.Equal(t, []string{"Cruz", "Ortiz"}, input.Last.Get())
}

func Test_NameFormatter_Format_invalid_pattern(t *testing.T) {
	formatter := name.NameFormatter{Id: id.New(), Name: "Test", Pattern: "{given}"}

	actual, err := formatter.Format(testName([]string{"Ann"}, nil, nil))

	assert.ErrorIs(t, err, name.ErrInvalidNameFormatter)
	assert.ErrorIs(t, err, name.ErrPattern)
	assert.Empty(t, actual)
}

func Test_NewNameFormatter(t *testing.T) {
	tcs := []struct {
		name        string
		fname       string
		description string
		pattern     string
		errs        []error
	}{
		{name: "required only", fname: "Western", pattern: westernPattern},
		{name: "all fields", fname: "Western", description: "First, middle, last.", pattern: westernPattern},
		{name: "invalid pattern", fname: "Western", pattern: "{given}", errs: []error{name.ErrPattern}},
		{name: "reports every failure", description: "a", pattern: "", errs: []error{name.ErrName, name.ErrDescription, name.ErrPattern}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := name.NewNameFormatter(tc.fname, tc.description, tc.pattern)

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrInvalidNameFormatter)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				assert.Equal(tt, name.NameFormatter{}, actual)
				return
			}

			assert.NoError(tt, err)
			assert.False(tt, actual.Id.IsZero())
			assert.Equal(tt, tc.fname, actual.Name)
			assert.Equal(tt, optioner.OfZero(tc.description), actual.Description)
			assert.Equal(tt, tc.pattern, actual.Pattern)
		})
	}
}

func Test_NewEmailFormatter(t *testing.T) {
	formatter, err := name.NewEmailFormatter("example.com", 3)
	require.NoError(t, err)
	assert.False(t, formatter.Id.IsZero())
	assert.Equal(t, name.EmailFormatterName, formatter.Name)
	assert.Equal(t, "{first[1]:normalize[3],lower}.{last[-1]:normalize[3],lower}@example.com", formatter.Pattern)

	actual, err := formatter.Format(testName([]string{"Zoë", "Ann"}, nil, []string{"Brontë", "Smith"}))
	require.NoError(t, err)
	assert.Equal(t, "zoe.smi@example.com", actual)

	unlimited := name.MustNewEmailFormatter("example.com", 0)
	actual, err = unlimited.Format(testName([]string{"Zoë"}, nil, []string{"Brontë"}))
	require.NoError(t, err)
	assert.Equal(t, "zoe.bronte@example.com", actual)

	_, err = name.NewEmailFormatter("example.com", -1)
	assert.ErrorIs(t, err, name.ErrPattern)

	_, err = name.NewEmailFormatter("{example}.com", 0)
	assert.ErrorIs(t, err, name.ErrPattern)

	assert.Panics(t, func() { name.MustNewEmailFormatter("example.com", -1) })
}

func Test_NameFormatter_JSON(t *testing.T) {
	const rawId = "924ef6d6-3b99-4f6b-8d42-c8d269cb7e2c"

	tcs := []struct {
		name     string
		input    name.NameFormatter
		expected string
	}{
		{
			name:     "absent description is omitted",
			input:    name.NameFormatter{Id: id.MustParse(rawId), Name: "Western", Pattern: westernPattern},
			expected: `{"id":"` + rawId + `","name":"Western","pattern":"` + westernPattern + `"}`,
		},
		{
			name:     "all fields",
			input:    name.NameFormatter{Id: id.MustParse(rawId), Name: "Western", Description: optioner.Some("First, middle, last."), Pattern: westernPattern},
			expected: `{"id":"` + rawId + `","name":"Western","description":"First, middle, last.","pattern":"` + westernPattern + `"}`,
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			data, err := json.Marshal(tc.input)
			assert.NoError(tt, err)
			assert.JSONEq(tt, tc.expected, string(data))

			var actual name.NameFormatter
			assert.NoError(tt, json.Unmarshal(data, &actual))
			assert.Equal(tt, tc.input, actual)
		})
	}
}

func Test_NameFormatter_UnmarshalJSON_invalid(t *testing.T) {
	const rawId = `"924ef6d6-3b99-4f6b-8d42-c8d269cb7e2c"`

	tcs := []struct {
		name  string
		input string
		err   error
	}{
		{name: "missing id", input: `{"name":"Western","pattern":"{first}"}`, err: name.ErrId},
		{name: "missing name", input: `{"id":` + rawId + `,"pattern":"{first}"}`, err: name.ErrName},
		{name: "empty description", input: `{"id":` + rawId + `,"name":"Western","description":"","pattern":"{first}"}`, err: name.ErrDescription},
		{name: "missing pattern", input: `{"id":` + rawId + `,"name":"Western"}`, err: name.ErrPattern},
		{name: "invalid pattern", input: `{"id":` + rawId + `,"name":"Western","pattern":"{given}"}`, err: name.ErrPattern},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			var actual name.NameFormatter
			err := json.Unmarshal([]byte(tc.input), &actual)

			assert.ErrorIs(tt, err, name.ErrInvalidNameFormatter)
			assert.ErrorIs(tt, err, tc.err)
			assert.Equal(tt, name.NameFormatter{}, actual)
		})
	}
}

func Test_NameFormatter_UnmarshalJSON_null(t *testing.T) {
	expected := name.MustNewNameFormatter("Western", "", westernPattern)
	actual := expected

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual)
}
