package language_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	hl7 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	iso_639 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func isoEntry() iso_639.ISO639 {
	return iso_639.MustNewISO639("deu", "ger", "deu", "de", "Individual", "Living", "German")
}

func hl7Entry() hl7.HL7Language {
	return hl7.MustNewHL7Language("de", "German")
}

func Test_Language_Validate(t *testing.T) {
	valid := func(fn func(*language.Language)) language.Language {
		l := language.Language{Id: id.MustParse(testId), Name: optioner.Some("German")}
		fn(&l)
		return l
	}

	tcs := []struct {
		name  string
		input language.Language
		errs  []error
	}{
		{name: "name only", input: valid(func(*language.Language) {})},
		{name: "all fields", input: valid(func(l *language.Language) {
			l.Aliases = optioner.Some([]string{"Deutsch"})
			l.ISO639 = optioner.Some(isoEntry())
			l.HL7Language = optioner.Some(hl7Entry())
		})},
		{name: "aliases only", input: valid(func(l *language.Language) {
			l.Name = optioner.None[string]()
			l.Aliases = optioner.Some([]string{"Deutsch"})
		})},
		{name: "empty", input: valid(func(l *language.Language) { l.Name = optioner.None[string]() }), errs: []error{language.ErrRequired}},
		{name: "name empty", input: valid(func(l *language.Language) { l.Name = optioner.Some("") }), errs: []error{language.ErrName}},
		{name: "name too long", input: valid(func(l *language.Language) { l.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{language.ErrName}},
		{name: "aliases empty", input: valid(func(l *language.Language) { l.Aliases = optioner.Some([]string{}) }), errs: []error{language.ErrAliases}},
		{name: "alias too long", input: valid(func(l *language.Language) { l.Aliases = optioner.Some([]string{strings.Repeat("a", 101)}) }), errs: []error{language.ErrAliases}},
		{name: "alias repeated", input: valid(func(l *language.Language) { l.Aliases = optioner.Some([]string{"Deutsch", "Deutsch"}) }), errs: []error{language.ErrAliases}},
		{name: "iso invalid", input: valid(func(l *language.Language) {
			entry := isoEntry()
			entry.Name = ""
			l.ISO639 = optioner.Some(entry)
		}), errs: []error{language.ErrISO639, iso_639.ErrName}},
		{name: "hl7 invalid", input: valid(func(l *language.Language) {
			entry := hl7Entry()
			entry.Name = "Germanic"
			l.HL7Language = optioner.Some(entry)
		}), errs: []error{language.ErrHL7Language, hl7.ErrName}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, language.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Language_JSON(t *testing.T) {
	actual := language.Language{Id: id.MustParse(testId), Name: optioner.Some("German"), HL7Language: optioner.Some(hl7Entry())}

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded language.Language
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`"}`), &decoded), language.ErrRequired)
}

func Test_LanguageDto(t *testing.T) {
	iso := isoEntry()
	hl := hl7Entry()
	actual := language.Language{Id: id.MustParse(testId), ISO639: optioner.Some(iso), HL7Language: optioner.Some(hl)}
	dto := actual.ToDto()
	assert.Equal(t, optioner.Some(iso.Id), dto.ISO639)
	assert.Equal(t, optioner.Some(hl.Id), dto.HL7Language)

	codes := resolve.Func[id.ID, iso_639.ISO639](func(key id.ID) (iso_639.ISO639, error) { return iso, nil })
	languages := resolve.Func[id.ID, hl7.HL7Language](func(key id.ID) (hl7.HL7Language, error) { return hl, nil })

	model, err := dto.ToModel(codes, languages)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
	assert.Equal(t, dto, model.ToDto())

	_, err = dto.ToModel(nil, languages)
	assert.ErrorIs(t, err, resolve.ErrResolve)

	require.NotEmpty(t, iso_639.ISO639Languages)
}
