package person_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func personResolvers() (resolver.Func[id.ID, name.NameRange], resolver.Func[id.ID, time.NamedDate]) {
	nameRanges := map[id.ID]name.NameRange{
		legalRangeId: legalNameRange(),
		birthRangeId: birthNameRange(),
	}

	names := resolver.Func[id.ID, name.NameRange](func(key id.ID) (name.NameRange, error) {
		if nameRange, ok := nameRanges[key]; ok {
			return nameRange, nil
		}

		return name.NameRange{}, assert.AnError
	})

	dates := resolver.Func[id.ID, time.NamedDate](func(key id.ID) (time.NamedDate, error) {
		if key == birthDateId {
			return birthDate(), nil
		}

		return time.NamedDate{}, assert.AnError
	})

	return names, dates
}

func Test_PersonDto_round_trip(t *testing.T) {
	model := validPerson()

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, []id.ID{legalRangeId, birthRangeId}, dto.Names.Get(), "order is kept")
	assert.Equal(t, []id.ID{birthDateId}, dto.Dates.Get())

	names, dates := personResolvers()
	actual, err := dto.ToModel(names, dates)
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	legal, ok := actual.LegalName()
	assert.True(t, ok)
	assert.Equal(t, legalNameRange().Name, legal, "the legal name survives the round trip")

	empty := person.Person{Id: personId}.ToDto()
	actual, err = empty.ToModel(nil, nil)
	assert.NoError(t, err, "resolvers are not needed without names or dates")
	assert.Equal(t, person.Person{Id: personId}, actual)
}

func Test_PersonDto_Validate(t *testing.T) {
	valid := validPerson().ToDto()

	tcs := []struct {
		name   string
		modify func(*person.PersonDto)
		errs   []error
	}{
		{name: "valid", modify: func(*person.PersonDto) {}},
		{name: "zero id", modify: func(d *person.PersonDto) { d.Id = id.Zero }, errs: []error{person.ErrId}},
		{name: "empty names", modify: func(d *person.PersonDto) { d.Names = optioner.Some([]id.ID{}) }, errs: []error{person.ErrNames}},
		{name: "zero name id", modify: func(d *person.PersonDto) { d.Names = optioner.Some([]id.ID{id.Zero}) }, errs: []error{person.ErrNames, person.ErrId}},
		{name: "empty dates", modify: func(d *person.PersonDto) { d.Dates = optioner.Some([]id.ID{}) }, errs: []error{person.ErrDates}},
		{name: "zero date id", modify: func(d *person.PersonDto) { d.Dates = optioner.Some([]id.ID{id.Zero}) }, errs: []error{person.ErrDates, person.ErrId}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			dto := valid
			tc.modify(&dto)
			err := dto.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, person.ErrInvalid)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_PersonDto_ToModel_unresolved(t *testing.T) {
	names, dates := personResolvers()

	dto := validPerson().ToDto()
	dto.Names = optioner.Some([]id.ID{legalRangeId, id.New()})
	dto.Dates = optioner.Some([]id.ID{id.New()})

	_, err := dto.ToModel(names, dates)
	assert.ErrorIs(t, err, resolver.ErrResolve)
	assert.ErrorContains(t, err, "names")
	assert.ErrorContains(t, err, "dates")
}

func Test_PersonDto_JSON(t *testing.T) {
	expected := validPerson().ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f",
		"names": ["1c3e5a7c-9e1b-4d3f-8b5d-7f9a1c3e5b6d", "6b8d0f2b-4c6e-4a8c-9e0a-2c4e6a8c0d1f"],
		"dates": ["8d0f2b4d-6e8a-4c0e-8a2c-4e6a8c0e2f3b"]
	}`, string(data))

	var actual person.PersonDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"9e1a3c5e-7b9d-4f1b-8d3f-5a7c9e1b3d4f","names":[]}`), &actual), person.ErrNames)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, expected, actual, "null leaves the DTO unchanged")
}
