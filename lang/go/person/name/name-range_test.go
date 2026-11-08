package name_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

var (
	nameRangeId = id.MustParse("4d2c8e6a-1b3f-4a5c-9d7e-0f2a4c6e8b1d")
	adaNameId   = id.MustParse("7a9c1e3b-5d7f-4b9d-8f1b-3d5f7a9c1e2b")
	marriedId   = id.MustParse("2b4d6f8a-0c2e-4f6a-9c8e-6a8c0e2f4b3d")
)

func adaName() name.Name {
	return name.MustCreate(adaNameId, nil, []string{"Ada"}, nil, []string{"Byron"}, nil)
}

func marriedDates() time.DateRange {
	return time.DateRange{
		Id:    marriedId,
		Start: time.MustParseDate("1815-12-10"),
		End:   time.MustParseDate("1835-07-08"),
	}
}

func validNameRange() name.NameRange {
	return name.NameRange{
		Id:    nameRangeId,
		Name:  adaName(),
		Range: optioner.Some(marriedDates()),
	}
}

func Test_NameRange_Validate(t *testing.T) {
	tcs := []struct {
		name   string
		modify func(*name.NameRange)
		errs   []error
	}{
		{name: "valid", modify: func(*name.NameRange) {}},
		{name: "no range", modify: func(n *name.NameRange) { n.Range = optioner.None[time.DateRange]() }},
		{
			name:   "zero id",
			modify: func(n *name.NameRange) { n.Id = id.Zero },
			errs:   []error{name.ErrInvalidNameRange, name.ErrId},
		},
		{
			name:   "invalid name",
			modify: func(n *name.NameRange) { n.Name = name.Name{Id: adaNameId} },
			errs:   []error{name.ErrInvalidNameRange, name.ErrName, name.ErrInvalid, name.ErrRequired},
		},
		{
			name: "invalid range",
			modify: func(n *name.NameRange) {
				dates := marriedDates()
				dates.Start, dates.End = dates.End, dates.Start
				n.Range = optioner.Some(dates)
			},
			errs: []error{name.ErrInvalidNameRange, name.ErrRange, time.ErrInvalidDateRange, time.ErrOrder},
		},
		{
			name:   "every failure is reported",
			modify: func(n *name.NameRange) { *n = name.NameRange{} },
			errs:   []error{name.ErrId, name.ErrName},
		},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			nameRange := validNameRange()
			tc.modify(&nameRange)
			err := nameRange.Validate()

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

func Test_NewNameRange(t *testing.T) {
	actual, err := name.NewNameRange(adaName(), optioner.None[time.DateRange]())
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero(), "gets a new ID")
	assert.False(t, actual.Range.Defined())

	_, err = name.NewNameRange(name.Name{}, optioner.None[time.DateRange]())
	assert.ErrorIs(t, err, name.ErrName)

	assert.Panics(t, func() { name.MustNewNameRange(name.Name{}, optioner.None[time.DateRange]()) })
}

func Test_NameRange_JSON(t *testing.T) {
	expected := validNameRange()

	data, err := json.Marshal(expected)
	assert.NoError(t, err)
	assert.JSONEq(t, `{
		"id": "4d2c8e6a-1b3f-4a5c-9d7e-0f2a4c6e8b1d",
		"name": {"id": "7a9c1e3b-5d7f-4b9d-8f1b-3d5f7a9c1e2b", "first": ["Ada"], "last": ["Byron"]},
		"range": {"id": "2b4d6f8a-0c2e-4f6a-9c8e-6a8c0e2f4b3d", "start": "1815-12-10", "end": "1835-07-08"}
	}`, string(data))

	var actual name.NameRange
	assert.NoError(t, json.Unmarshal(data, &actual))
	assert.Equal(t, expected, actual)

	expected.Range = optioner.None[time.DateRange]()
	data, err = json.Marshal(expected)
	assert.NoError(t, err)
	assert.NotContains(t, string(data), "range", "absent range is omitted")

	before := actual
	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"4d2c8e6a-1b3f-4a5c-9d7e-0f2a4c6e8b1d"}`), &actual), name.ErrName)
	assert.Equal(t, before, actual, "invalid JSON leaves the value unchanged")

	assert.NoError(t, json.Unmarshal([]byte(`null`), &actual))
	assert.Equal(t, before, actual, "null leaves the value unchanged")
}
