package person_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

var (
	personId     = id.MustParse("9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f")
	legalRangeId = id.MustParse("1c3e5a7c-9e1b-4d3f-8b5d-7f9a1c3e5b6d")
	legalNameId  = id.MustParse("5f7b9d1f-3a5c-4e7a-9a1c-1e3a5c7e9f0a")
	birthNameId  = id.MustParse("3a5c7e9a-1b3d-4f5b-8d7f-9b1d3f5a7c8e")
	birthRangeId = id.MustParse("6b8d0f2b-4c6e-4a8c-9e0a-2c4e6a8c0d1f")
	birthDateId  = id.MustParse("8d0f2b4d-6e8a-4c0e-8a2c-4e6a8c0e2f3b")
)

func legalNameRange() name.NameRange {
	return name.NameRange{
		Id:   legalRangeId,
		Name: name.MustCreate(legalNameId, nil, []string{"Ada"}, nil, []string{"Lovelace"}, nil),
	}
}

func birthNameRange() name.NameRange {
	return name.NameRange{
		Id:   birthRangeId,
		Name: name.MustCreate(birthNameId, nil, []string{"Ada"}, nil, []string{"Byron"}, nil),
		Range: optioner.Some(time.DateRange{
			Id:    id.MustParse("0a2c4e6a-8c0e-4a2c-9e4a-6c8e0a2c4e5f"),
			Start: time.MustParseDate("1815-12-10"),
			End:   time.MustParseDate("1835-07-08"),
		}),
	}
}

func birthDate() time.NamedDate {
	return time.NamedDate{
		Id:           birthDateId,
		Name:         "Date of Birth",
		Abbreviation: optioner.Some("DOB"),
		Date:         time.MustParseDate("1815-12-10"),
	}
}

func validPerson() person.Person {
	return person.Person{
		Id:    personId,
		Names: optioner.Some([]name.NameRange{legalNameRange(), birthNameRange()}),
		Dates: optioner.Some([]time.NamedDate{birthDate()}),
	}
}

func Test_Person_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		modify func(*person.Person)
		errs   []error
	}{
		{name: "valid", modify: func(*person.Person) {}},
		{name: "no names", modify: func(p *person.Person) { p.Names = optioner.None[[]name.NameRange]() }},
		{name: "no dates", modify: func(p *person.Person) { p.Dates = optioner.None[[]time.NamedDate]() }},
		{name: "id only", modify: func(p *person.Person) { *p = person.Person{Id: personId} }},
		{
			name:   "zero id",
			modify: func(p *person.Person) { p.Id = id.Zero },
			errs:   []error{person.ErrInvalid, person.ErrId},
		},
		{
			name:   "present but empty names",
			modify: func(p *person.Person) { p.Names = optioner.Some([]name.NameRange{}) },
			errs:   []error{person.ErrInvalid, person.ErrNames},
		},
		{
			name:   "invalid name range",
			modify: func(p *person.Person) { p.Names = optioner.Some([]name.NameRange{{Id: legalRangeId}}) },
			errs:   []error{person.ErrInvalid, person.ErrNames, name.ErrInvalidNameRange},
		},
		{
			name:   "present but empty dates",
			modify: func(p *person.Person) { p.Dates = optioner.Some([]time.NamedDate{}) },
			errs:   []error{person.ErrInvalid, person.ErrDates},
		},
		{
			name:   "invalid named date",
			modify: func(p *person.Person) { p.Dates = optioner.Some([]time.NamedDate{{Id: birthDateId}}) },
			errs:   []error{person.ErrInvalid, person.ErrDates, time.ErrInvalidNamedDate},
		},
		{
			name: "every failure is reported",
			modify: func(p *person.Person) {
				*p = person.Person{Names: optioner.Some([]name.NameRange{}), Dates: optioner.Some([]time.NamedDate{})}
			},
			errs: []error{person.ErrId, person.ErrNames, person.ErrDates},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			p := validPerson()
			tc.modify(&p)
			err := p.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_Person_LegalName(t *testing.T) {
	actual, ok := validPerson().LegalName()
	assert.True(t, ok)
	assert.Equal(t, legalNameRange().Name, actual, "the first of the Names")

	actual, ok = person.Person{Id: personId}.LegalName()
	assert.False(t, ok, "no names")
	assert.Equal(t, name.Name{}, actual)

	actual, ok = person.Person{Id: personId, Names: optioner.Some([]name.NameRange{})}.LegalName()
	assert.False(t, ok, "present but empty names")
	assert.Equal(t, name.Name{}, actual)
}

func Test_New(t *testing.T) {
	actual, err := person.New([]name.NameRange{legalNameRange()}, nil)
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero(), "gets a new ID")
	assert.True(t, actual.Names.Defined())
	assert.False(t, actual.Dates.Defined(), "nil dates are not present")

	actual, err = person.New([]name.NameRange{}, []time.NamedDate{})
	assert.NoError(t, err, "empty slices are not present")
	assert.False(t, actual.Names.Defined())

	_, err = person.New([]name.NameRange{{Id: legalRangeId}}, nil)
	assert.ErrorIs(t, err, person.ErrNames)

	assert.Panics(t, func() { person.MustNew(nil, []time.NamedDate{{}}) })
}

func Test_Person_JSON(t *testing.T) {
	expected := validPerson()
	expected.Names = optioner.Some([]name.NameRange{legalNameRange()})

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f",
		"names": [{
			"id": "1c3e5a7c-9e1b-4d3f-8b5d-7f9a1c3e5b6d",
			"name": {"id": "5f7b9d1f-3a5c-4e7a-9a1c-1e3a5c7e9f0a", "first": ["Ada"], "last": ["Lovelace"]}
		}],
		"dates": [{
			"id": "8d0f2b4d-6e8a-4c0e-8a2c-4e6a8c0e2f3b",
			"name": "Date of Birth",
			"abbreviation": "DOB",
			"date": "1815-12-10"
		}]
	}`, string(data))

	var actual person.Person
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	data, err = json.Marshal(person.Person{Id: personId})
	assert.NoError(t, err)
	assert.JSONEq(t, `{"id":"9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f"}`, string(data), "absent lists are omitted")
}

func Test_Person_UnmarshalJSON(t *testing.T) {
	valid := person.Person{Id: personId}

	tcs := []struct {
		name     string
		input    string
		start    person.Person
		expected person.Person
		err      error
	}{
		{name: "id only", input: `{"id":"9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f"}`, expected: valid},
		{name: "null leaves value unchanged", input: `null`, start: valid, expected: valid},
		{
			name:     "empty names leaves value unchanged",
			input:    `{"id":"9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f","names":[]}`,
			start:    valid,
			expected: valid,
			err:      person.ErrNames,
		},
		{name: "empty dates", input: `{"id":"9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f","dates":[]}`, err: person.ErrDates},
		{name: "missing id", input: `{}`, err: person.ErrId},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual := tc.start
			err := actual.UnmarshalJSON([]byte(tc.input))

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			} else {
				assert.NoError(tt, err)
			}

			assert.Equal(tt, tc.expected, actual)
		})
	}
}
