package person_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	hl7 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	iso "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func Test_Sex_Validate(t *testing.T) {
	female := iso.MustNewISOIEC5218("2", "Female", "The person is female.")
	gender := hl7.MustNewHL7AdministrativeGender("female", "Female", "Female.")

	valid := func(fn func(*person.Sex)) person.Sex {
		s := person.Sex{Id: id.MustParse(testId), Name: optioner.Some("Female")}
		fn(&s)
		return s
	}

	tcs := []struct {
		name  string
		input person.Sex
		errs  []error
	}{
		{name: "name only", input: valid(func(*person.Sex) {})},
		{name: "all fields", input: valid(func(s *person.Sex) {
			s.Description = optioner.Some(description.Description("Female."))
			s.ISOIEC5218 = optioner.Some(female)
			s.HL7AdministrativeGender = optioner.Some(gender)
		})},
		{name: "codes only", input: valid(func(s *person.Sex) {
			s.Name = optioner.None[string]()
			s.ISOIEC5218 = optioner.Some(female)
		})},
		{name: "empty", input: valid(func(s *person.Sex) { s.Name = optioner.None[string]() }), errs: []error{person.ErrInvalidSex, person.ErrRequired}},
		{name: "name empty", input: valid(func(s *person.Sex) { s.Name = optioner.Some("") }), errs: []error{person.ErrInvalidSex, person.ErrName}},
		{name: "name too long", input: valid(func(s *person.Sex) { s.Name = optioner.Some(strings.Repeat("a", 51)) }), errs: []error{person.ErrInvalidSex, person.ErrName}},
		{name: "description empty", input: valid(func(s *person.Sex) { s.Description = optioner.Some(description.Description("")) }), errs: []error{person.ErrInvalidSex, person.ErrDescription, description.ErrInvalid}},
		{name: "iso invalid", input: valid(func(s *person.Sex) { s.ISOIEC5218 = optioner.Some(iso.ISOIEC5218{Code: "3"}) }), errs: []error{person.ErrInvalidSex, person.ErrISOIEC5218, iso.ErrCode}},
		{name: "hl7 invalid", input: valid(func(s *person.Sex) { s.HL7AdministrativeGender = optioner.Some(hl7.HL7AdministrativeGender{Code: "x"}) }), errs: []error{person.ErrInvalidSex, person.ErrHL7AdministrativeGender, hl7.ErrCode}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Sex_JSON_and_DTO(t *testing.T) {
	female := iso.MustNewISOIEC5218("2", "Female", "The person is female.")
	gender := hl7.MustNewHL7AdministrativeGender("female", "Female", "Female.")
	actual := person.MustNewSex(optioner.Some("Female"), optioner.None[description.Description](), optioner.Some(female), optioner.Some(gender))

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded person.Sex
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	dto := actual.ToDto()
	assert.Equal(t, optioner.Some(female.Id), dto.ISOIEC5218)

	isos := resolve.Func[id.ID, iso.ISOIEC5218](func(id.ID) (iso.ISOIEC5218, error) { return female, nil })
	genders := resolve.Func[id.ID, hl7.HL7AdministrativeGender](func(id.ID) (hl7.HL7AdministrativeGender, error) { return gender, nil })

	model, err := dto.ToModel(isos, genders)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)

	_, err = dto.ToModel(nil, genders)
	assert.Error(t, err)
}

func Test_Sex_data(t *testing.T) {
	require.NotEmpty(t, person.Sexes)
	seen := map[string]int{}

	for i, sex := range person.Sexes {
		assert.NoError(t, sex.Validate())
		require.True(t, sex.Name.Defined())
		if j, ok := seen[sex.Name.Get()]; ok {
			t.Fatalf("sex %q repeats [%d]", sex.Name.Get(), j)
		}
		seen[sex.Name.Get()] = i
	}
}
