package name_test

import (
	"encoding/json"
	"errors"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func Test_CategorizedNameDto_Validate(t *testing.T) {
	n, category := testCategorizedNameParts()

	valid := func(fn func(*name.CategorizedNameDto)) name.CategorizedNameDto {
		dto := name.CategorizedNameDto{
			Id:       id.MustParse(testId),
			Name:     n.Id,
			Category: category.Id,
		}
		fn(&dto)
		return dto
	}

	tcs := []struct {
		name  string
		input name.CategorizedNameDto
		errs  []error
	}{
		{name: "required only", input: valid(func(*name.CategorizedNameDto) {})},
		{name: "all fields", input: valid(func(d *name.CategorizedNameDto) {
			d.ActivePeriod = testActivePeriod()
		})},
		{name: "active period absent", input: valid(func(d *name.CategorizedNameDto) {
			d.ActivePeriod = optioner.None[time.DateTimeRange]()
		})},
		{name: "name id zero is valid", input: valid(func(d *name.CategorizedNameDto) { d.Name = id.Zero() })},
		{name: "active period zero", input: valid(func(d *name.CategorizedNameDto) {
			d.ActivePeriod = optioner.Some(time.DateTimeRange{})
		}), errs: []error{name.ErrCategorizedName, name.ErrActivePeriod, time.ErrInvalidDateTimeRange}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, name.ErrCategorizedName)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_CategorizedNameDto_ToModel_ActivePeriod(t *testing.T) {
	n, category := testCategorizedNameParts()

	names := resolve.Func[id.ID, name.Name](func(key id.ID) (name.Name, error) { return n, nil })
	categories := resolve.Func[id.ID, name.NameCategory](func(key id.ID) (name.NameCategory, error) { return category, nil })

	dto := name.CategorizedNameDto{
		Id:           id.MustParse(testId),
		Name:         n.Id,
		Category:     category.Id,
		ActivePeriod: testActivePeriod(),
	}

	actual, err := dto.ToModel(names, categories)
	assert.NoError(t, err)
	assert.Equal(t, testActivePeriod(), actual.ActivePeriod)
	assert.Equal(t, dto, actual.ToDto())

	absent := dto
	absent.ActivePeriod = optioner.None[time.DateTimeRange]()

	actual, err = absent.ToModel(names, categories)
	assert.NoError(t, err)
	assert.False(t, actual.ActivePeriod.Defined())
	assert.Equal(t, absent, actual.ToDto())

	failing := resolve.Func[id.ID, name.Name](func(id.ID) (name.Name, error) { return name.Name{}, errors.New("missing name") })
	_, err = dto.ToModel(failing, categories)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}

func Test_CategorizedNameDto_JSON(t *testing.T) {
	n, category := testCategorizedNameParts()

	dto := name.CategorizedNameDto{
		Id:           id.MustParse(testId),
		Name:         n.Id,
		Category:     category.Id,
		ActivePeriod: testActivePeriod(),
	}

	raw, err := json.Marshal(dto)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "active-period")
	assert.JSONEq(t, `"1939-01-01T00:00:00Z/1966-12-31T23:59:59Z"`, string(fields["active-period"]))

	var decoded name.CategorizedNameDto
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, dto, decoded)

	absent := dto
	absent.ActivePeriod = optioner.None[time.DateTimeRange]()

	raw, err = json.Marshal(absent)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "active-period")

	decoded = name.CategorizedNameDto{}
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, absent, decoded)
}
