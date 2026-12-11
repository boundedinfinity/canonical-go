package fingerprint_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/biometric/fingerprint"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func testPerson() person.Person {
	n := name.MustNew(nil, "Ada", nil, "Lovelace", nil, nil)
	category := name.MustNewNameCategory("Legal", "")
	categorized := name.MustNewCategorizedName(n, category, optioner.None[time.DateTimeRange]())

	return person.MustNew(
		[]name.CategorizedName{categorized},
		optioner.None[int](),
		optioner.None[person.Sex](),
		optioner.None[person.Ethnicity](),
		optioner.None[[]time.CategorizedDate](),
		optioner.None[person.BodyMeasurement](),
		optioner.None[[]language.Language](),
		optioner.None[int](),
		optioner.None[[]email_address.EmailAddress](),
		optioner.None[int](),
		optioner.None[[]mailing_address.MailingAddress](),
		optioner.None[int](),
		optioner.None[description.Description](),
		optioner.None[[]label.Label](),
	)
}

func validFingerprint(fn func(*fingerprint.Fingerprint)) fingerprint.Fingerprint {
	value := fingerprint.Fingerprint{Id: id.MustParse(testId), Template: "ZmFjZS10ZW1wbGF0ZQ=="}
	fn(&value)
	return value
}

func Test_Fingerprint_Validate(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")
	other := label.MustNew("Work", []string{"WK"}, "")
	p := testPerson()

	tcs := []struct {
		name  string
		input fingerprint.Fingerprint
		errs  []error
	}{
		{name: "template only", input: validFingerprint(func(*fingerprint.Fingerprint) {})},
		{name: "all fields", input: validFingerprint(func(f *fingerprint.Fingerprint) {
			f.Person = optioner.Some(p)
			f.Description = optioner.Some(description.Description("Recorded at enrolment."))
			f.Labels = optioner.Some([]label.Label{l})
		})},
		{name: "nil id is valid", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Id = id.Zero() })},
		{name: "template empty", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Template = "" }), errs: []error{fingerprint.ErrTemplate}},
		{name: "person invalid", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Person = optioner.Some(person.Person{Id: id.Random()}) }), errs: []error{fingerprint.ErrPerson}},
		{name: "description empty", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Description = optioner.Some(description.Description("")) }), errs: []error{fingerprint.ErrDescription}},
		{name: "labels empty", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Labels = optioner.Some([]label.Label{}) }), errs: []error{fingerprint.ErrLabels}},
		{name: "label repeated", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Labels = optioner.Some([]label.Label{l, other, l}) }), errs: []error{fingerprint.ErrLabels}},
		{name: "label invalid", input: validFingerprint(func(f *fingerprint.Fingerprint) { f.Labels = optioner.Some([]label.Label{{Id: id.Random()}}) }), errs: []error{fingerprint.ErrLabels, label.ErrInvalid}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, fingerprint.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Fingerprint_New(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")
	p := testPerson()

	actual, err := fingerprint.New("  ZmFjZS10ZW1wbGF0ZQ==  ", optioner.Some(p), " Recorded at enrolment. ", []label.Label{l})
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())
	assert.Equal(t, "  ZmFjZS10ZW1wbGF0ZQ==  ", actual.Template)
	assert.Equal(t, optioner.Some(p), actual.Person)
	assert.Equal(t, optioner.Some(description.Description("Recorded at enrolment.")), actual.Description)
	assert.Equal(t, optioner.Some([]label.Label{l}), actual.Labels)

	bare, err := fingerprint.New("ZmFjZS10ZW1wbGF0ZQ==", optioner.None[person.Person](), "", nil)
	assert.NoError(t, err)
	assert.False(t, bare.Person.Defined())
	assert.False(t, bare.Description.Defined())
	assert.False(t, bare.Labels.Defined())

	_, err = fingerprint.New("", optioner.None[person.Person](), "", nil)
	assert.ErrorIs(t, err, fingerprint.ErrTemplate)

	assert.Panics(t, func() { fingerprint.MustNew("", optioner.None[person.Person](), "", nil) })
}

func Test_Fingerprint_JSON(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")
	p := testPerson()
	actual := validFingerprint(func(f *fingerprint.Fingerprint) {
		f.Person = optioner.Some(p)
		f.Description = optioner.Some(description.Description("Recorded at enrolment."))
		f.Labels = optioner.Some([]label.Label{l})
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "template")
	assert.Contains(t, fields, "person")
	assert.Contains(t, fields, "labels")

	var decoded fingerprint.Fingerprint
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	// Absent optional parts are omitted, not written as null.
	bare := validFingerprint(func(*fingerprint.Fingerprint) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "person")
	assert.NotContains(t, fields, "description")
	assert.NotContains(t, fields, "labels")

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`","template":""}`), &decoded), fingerprint.ErrTemplate)
}

func Test_FingerprintDto(t *testing.T) {
	l := label.MustNew("Home", []string{"HM"}, "")
	p := testPerson()
	actual := validFingerprint(func(f *fingerprint.Fingerprint) {
		f.Person = optioner.Some(p)
		f.Labels = optioner.Some([]label.Label{l})
	})

	dto := actual.ToDto()
	assert.Equal(t, optioner.Some(p.Id), dto.Person)
	assert.Equal(t, optioner.Some([]id.ID{l.Id}), dto.Labels)
	assert.Equal(t, actual.Description, dto.Description)

	people := resolve.Func[id.ID, person.Person](func(key id.ID) (person.Person, error) { return p, nil })
	labels := resolve.Func[id.ID, label.Label](func(key id.ID) (label.Label, error) { return l, nil })

	model, err := dto.ToModel(people, labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	// A DTO with no references resolves with nil resolvers.
	bare := validFingerprint(func(*fingerprint.Fingerprint) {})
	model, err = bare.ToDto().ToModel(nil, nil)
	assert.NoError(t, err)
	assert.Equal(t, bare, model)

	missing := dto
	missing.Person = optioner.Some(id.Random())

	_, err = missing.ToModel(resolve.Func[id.ID, person.Person](func(id.ID) (person.Person, error) {
		return person.Person{}, errors.New("missing person")
	}), labels)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}
