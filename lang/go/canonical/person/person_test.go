package person_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/email-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/address/mailing-address"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/language"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	hl7_language "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-language"
	iso_639 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-639"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func legalName() name.CategorizedName {
	category := name.MustNewNameCategory("Legal", "")
	return name.MustNewCategorizedName(name.MustNew(nil, "Mary", nil, "Smith", nil, nil), category, optioner.None[time.DateTimeRange]())
}

func birthDate() time.CategorizedDate {
	return time.MustNewCategorizedDate(time.MustParseDate("1990-07-14"), time.MustNewDateCategory("Birth", ""))
}

func english() language.Language {
	return language.MustNew(optioner.Some("English"), optioner.None[[]string](), optioner.None[iso_639.ISO639](), optioner.None[hl7_language.HL7Language]())
}

func postNameTest() email_address.EmailAddress {
	return email_address.MustNew("mary@example.com", "", nil, optioner.None[time.DateTimeRange]())
}

func customerLabel() label.Label {
	return label.MustNew("Customer", []string{"CU"}, "")
}

func female() person.Sex {
	return person.MustNewSex(optioner.Some("Female"), optioner.None[description.Description](), optioner.None[iso_iec_5218.ISOIEC5218](), optioner.None[hl7_administrative_gender.HL7AdministrativeGender]())
}

func minimalPerson(fn func(*person.Person)) person.Person {
	p := person.Person{Id: id.MustParse(testId), Names: []name.CategorizedName{legalName()}}
	fn(&p)
	return p
}

func Test_Person_Validate(t *testing.T) {
	other := name.MustNewCategorizedName(name.MustNew(nil, "Molly", nil, "", nil, nil), name.MustNewNameCategory("Nickname", ""), optioner.None[time.DateTimeRange]())
	otherEmail := email_address.MustNew("molly@example.com", "", nil, optioner.None[time.DateTimeRange]())
	duplicateEmail := postNameTest()
	duplicateLang := english()
	duplicateLabel := customerLabel()

	tcs := []struct {
		name  string
		input person.Person
		errs  []error
	}{
		{name: "names only", input: minimalPerson(func(*person.Person) {})},
		{name: "all fields", input: minimalPerson(func(p *person.Person) {
			p.PreferredName = optioner.Some(0)
			p.Sex = optioner.Some(female())
			p.Dates = optioner.Some([]time.CategorizedDate{birthDate()})
			p.Languages = optioner.Some([]language.Language{english()})
			p.PreferredLanguage = optioner.Some(0)
			p.EmailAddresses = optioner.Some([]email_address.EmailAddress{postNameTest()})
			p.PreferredEmailAddress = optioner.Some(0)
			p.Description = optioner.Some(description.Description("A person."))
			p.Labels = optioner.Some([]label.Label{customerLabel()})
		})},
		{name: "no names", input: minimalPerson(func(p *person.Person) { p.Names = nil }), errs: []error{person.ErrNames}},
		{name: "duplicate names", input: minimalPerson(func(p *person.Person) { n := legalName(); p.Names = []name.CategorizedName{n, n} }), errs: []error{person.ErrNames}},
		{name: "invalid name", input: minimalPerson(func(p *person.Person) {
			p.Names = []name.CategorizedName{{Id: id.Random(), Name: name.Name{Id: id.Random()}, Category: name.MustNewNameCategory("Legal", "")}}
		}), errs: []error{person.ErrNames, name.ErrInvalid}},
		{name: "preferred name too large", input: minimalPerson(func(p *person.Person) { p.PreferredName = optioner.Some(1) }), errs: []error{person.ErrPreferredName}},
		{name: "preferred name negative", input: minimalPerson(func(p *person.Person) { p.PreferredName = optioner.Some(-1) }), errs: []error{person.ErrPreferredName}},
		{name: "two birth dates", input: minimalPerson(func(p *person.Person) {
			first := birthDate()
			second := time.MustNewCategorizedDate(time.MustParseDate("2000-01-01"), time.MustNewDateCategory("Birth", ""))
			p.Dates = optioner.Some([]time.CategorizedDate{first, second})
		}), errs: []error{person.ErrDates}},
		{name: "preferred language without languages", input: minimalPerson(func(p *person.Person) { p.PreferredLanguage = optioner.Some(0) }), errs: []error{person.ErrPreferredLanguage}},
		{name: "preferred language too large", input: minimalPerson(func(p *person.Person) {
			p.Languages = optioner.Some([]language.Language{english()})
			p.PreferredLanguage = optioner.Some(1)
		}), errs: []error{person.ErrPreferredLanguage}},
		{name: "preferred email without addresses", input: minimalPerson(func(p *person.Person) { p.PreferredEmailAddress = optioner.Some(0) }), errs: []error{person.ErrPreferredEmailAddress}},
		{name: "duplicate email addresses", input: minimalPerson(func(p *person.Person) {
			p.EmailAddresses = optioner.Some([]email_address.EmailAddress{duplicateEmail, duplicateEmail})
		}), errs: []error{person.ErrEmailAddresses}},
		{name: "duplicate labels", input: minimalPerson(func(p *person.Person) { p.Labels = optioner.Some([]label.Label{duplicateLabel, duplicateLabel}) }), errs: []error{person.ErrLabels}},
		{name: "description empty", input: minimalPerson(func(p *person.Person) { p.Description = optioner.Some(description.Description("")) }), errs: []error{person.ErrDescription, description.ErrInvalid}},
		{name: "duplicate languages", input: minimalPerson(func(p *person.Person) { p.Languages = optioner.Some([]language.Language{duplicateLang, duplicateLang}) }), errs: []error{person.ErrLanguages}},
		{name: "distinct names are valid", input: minimalPerson(func(p *person.Person) { p.Names = []name.CategorizedName{legalName(), other} })},
		{name: "distinct emails are valid", input: minimalPerson(func(p *person.Person) {
			p.EmailAddresses = optioner.Some([]email_address.EmailAddress{postNameTest(), otherEmail})
			p.PreferredEmailAddress = optioner.Some(1)
		})},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, person.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Person_JSON_and_DTO(t *testing.T) {
	legal := legalName()
	sex := female()
	birth := birthDate()
	lang := english()
	email := postNameTest()
	lbl := customerLabel()
	desc := description.Description("A person.")

	actual := person.MustNew(
		[]name.CategorizedName{legal},
		optioner.Some(0),
		optioner.Some(sex),
		optioner.None[person.Ethnicity](),
		optioner.Some([]time.CategorizedDate{birth}),
		optioner.None[person.BodyMeasurement](),
		optioner.Some([]language.Language{lang}),
		optioner.Some(0),
		optioner.Some([]email_address.EmailAddress{email}),
		optioner.Some(0),
		optioner.None[[]mailing_address.MailingAddress](),
		optioner.None[int](),
		optioner.Some(desc),
		optioner.Some([]label.Label{lbl}),
	)

	raw, err := json.Marshal(actual)
	require.NoError(t, err)

	var decoded person.Person
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Len(t, dto.Names, 1)
	assert.Equal(t, optioner.Some(sex.Id), dto.Sex)

	names := resolve.Func[id.ID, name.CategorizedName](func(id.ID) (name.CategorizedName, error) { return legal, nil })
	sexes := resolve.Func[id.ID, person.Sex](func(id.ID) (person.Sex, error) { return sex, nil })
	dates := resolve.Func[id.ID, time.CategorizedDate](func(id.ID) (time.CategorizedDate, error) { return birth, nil })
	languages := resolve.Func[id.ID, language.Language](func(id.ID) (language.Language, error) { return lang, nil })
	emails := resolve.Func[id.ID, email_address.EmailAddress](func(id.ID) (email_address.EmailAddress, error) { return email, nil })
	labels := resolve.Func[id.ID, label.Label](func(id.ID) (label.Label, error) { return lbl, nil })

	model, err := dto.ToModel(names, sexes, nil, dates, nil, nil, languages, emails, nil, labels)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
	assert.Equal(t, dto, model.ToDto())

	_, err = dto.ToModel(nil, sexes, nil, dates, nil, nil, languages, emails, nil, labels)
	assert.Error(t, err)

	bad := person.PersonDto{Id: id.MustParse(testId)}
	assert.ErrorIs(t, bad.Validate(), person.ErrNames)
}
