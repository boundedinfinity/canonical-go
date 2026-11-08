package name_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/resolver"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func nameRangeResolvers() (resolver.Func[id.ID, name.Name], resolver.Func[id.ID, time.DateRange]) {
	names := resolver.Func[id.ID, name.Name](func(key id.ID) (name.Name, error) {
		if key == adaNameId {
			return adaName(), nil
		}

		return name.Name{}, assert.AnError
	})

	ranges := resolver.Func[id.ID, time.DateRange](func(key id.ID) (time.DateRange, error) {
		if key == marriedId {
			return marriedDates(), nil
		}

		return time.DateRange{}, assert.AnError
	})

	return names, ranges
}

func Test_NameRangeDto_round_trip(t *testing.T) {
	model := validNameRange()

	dto := model.ToDto()
	assert.Equal(t, model.Id, dto.Id)
	assert.Equal(t, adaNameId, dto.Name)
	assert.Equal(t, marriedId, dto.Range.Get())

	names, ranges := nameRangeResolvers()
	actual, err := dto.ToModel(names, ranges)
	assert.NoError(t, err)
	assert.Equal(t, model, actual)

	model.Range = optioner.None[time.DateRange]()
	dto = model.ToDto()
	assert.False(t, dto.Range.Defined())

	actual, err = dto.ToModel(names, nil)
	assert.NoError(t, err, "the ranges resolver is not needed without a range")
	assert.Equal(t, model, actual)
}

func Test_NameRangeDto_Validate(t *testing.T) {
	valid := validNameRange().ToDto()

	tcs := []struct {
		name   string
		modify func(*name.NameRangeDto)
		errs   []error
	}{
		{name: "valid", modify: func(*name.NameRangeDto) {}},
		{name: "zero id", modify: func(d *name.NameRangeDto) { d.Id = id.Zero }, errs: []error{name.ErrId}},
		{name: "zero name id", modify: func(d *name.NameRangeDto) { d.Name = id.Zero }, errs: []error{name.ErrName}},
		{name: "zero range id", modify: func(d *name.NameRangeDto) { d.Range = optioner.Some(id.Zero) }, errs: []error{name.ErrRange}},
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

			assert.ErrorIs(tt, err, name.ErrInvalidNameRange)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_NameRangeDto_ToModel_unresolved(t *testing.T) {
	names, ranges := nameRangeResolvers()

	dto := validNameRange().ToDto()
	dto.Name = id.New()
	dto.Range = optioner.Some(id.New())

	_, err := dto.ToModel(names, ranges)
	assert.ErrorIs(t, err, resolver.ErrResolve)
	assert.ErrorContains(t, err, "name")
	assert.ErrorContains(t, err, "range")
}

func Test_NameRangeDto_JSON(t *testing.T) {
	expected := validNameRange().ToDto()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "4d2c8e6a-1b3f-4a5c-9d7e-0f2a4c6e8b1d",
		"name": "7a9c1e3b-5d7f-4b9d-8f1b-3d5f7a9c1e2b",
		"range": "2b4d6f8a-0c2e-4f6a-9c8e-6a8c0e2f4b3d"
	}`, string(data))

	var actual name.NameRangeDto
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"4d2c8e6a-1b3f-4a5c-9d7e-0f2a4c6e8b1d"}`), &actual), name.ErrName)
	assert.Equal(t, expected, actual, "invalid JSON leaves the DTO unchanged")
}
