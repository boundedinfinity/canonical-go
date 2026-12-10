package name_test

import (
	"encoding/json"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/name"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

func testCategorizedNameParts() (name.Name, name.NameCategory) {
	n := name.MustNew(nil, "Mark", nil, "Twain", nil, nil)
	category := name.MustNewNameCategory("Pen Name", "")
	return n, category
}

func testActivePeriod() optioner.Option[time.DateTimeRange] {
	return optioner.Some(time.MustNewDateTimeRange(
		time.MustParseDateTime("1939-01-01T00:00:00Z"),
		time.MustParseDateTime("1966-12-31T23:59:59Z"),
	))
}

func Test_CategorizedName_Validate(t *testing.T) {
	n, category := testCategorizedNameParts()

	valid := func(fn func(*name.CategorizedName)) name.CategorizedName {
		categorized := name.CategorizedName{
			Id:       id.MustParse(testId),
			Name:     n,
			Category: category,
		}
		fn(&categorized)
		return categorized
	}

	tcs := []struct {
		name  string
		input name.CategorizedName
		errs  []error
	}{
		{name: "required only", input: valid(func(*name.CategorizedName) {})},
		{name: "all fields", input: valid(func(c *name.CategorizedName) {
			c.ActivePeriod = testActivePeriod()
		})},
		{name: "active period absent", input: valid(func(c *name.CategorizedName) {
			c.ActivePeriod = optioner.None[time.DateTimeRange]()
		})},
		{name: "id zero is valid", input: valid(func(c *name.CategorizedName) { c.Id = id.Zero() })},
		{name: "name missing", input: valid(func(c *name.CategorizedName) {
			c.Name = name.Name{}
		}), errs: []error{name.ErrCategorizedName, name.ErrName}},
		{name: "category missing", input: valid(func(c *name.CategorizedName) {
			c.Category = name.NameCategory{}
		}), errs: []error{name.ErrCategorizedName, name.ErrCategory}},
		{name: "active period zero", input: valid(func(c *name.CategorizedName) {
			c.ActivePeriod = optioner.Some(time.DateTimeRange{})
		}), errs: []error{name.ErrCategorizedName, name.ErrActivePeriod, time.ErrInvalidDateTimeRange}},
		{name: "active period start after end", input: valid(func(c *name.CategorizedName) {
			c.ActivePeriod = optioner.Some(time.DateTimeRange{
				Start: time.MustParseDateTime("1966-12-31T23:59:59Z"),
				End:   time.MustParseDateTime("1939-01-01T00:00:00Z"),
			})
		}), errs: []error{name.ErrCategorizedName, name.ErrActivePeriod, time.ErrDateTimeRangeOrder}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.Error(tt, err)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_CategorizedName_New_And_MustNew(t *testing.T) {
	n, category := testCategorizedNameParts()

	actual, err := name.NewCategorizedName(n, category, testActivePeriod())
	assert.NoError(t, err)
	assert.NotEqual(t, id.Zero(), actual.Id)
	assert.Equal(t, testActivePeriod(), actual.ActivePeriod)

	absent, err := name.NewCategorizedName(n, category, optioner.None[time.DateTimeRange]())
	assert.NoError(t, err)
	assert.False(t, absent.ActivePeriod.Defined())

	_, err = name.NewCategorizedName(n, category, optioner.Some(time.DateTimeRange{}))
	assert.ErrorIs(t, err, name.ErrActivePeriod)

	assert.Equal(t, testActivePeriod(), name.MustNewCategorizedName(n, category, testActivePeriod()).ActivePeriod)
}

func Test_CategorizedName_JSON(t *testing.T) {
	n, category := testCategorizedNameParts()

	withPeriod := name.MustNewCategorizedName(n, category, testActivePeriod())
	raw, err := json.Marshal(withPeriod)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))

	assert.Contains(t, fields, "active-period")
	assert.JSONEq(t, `"1939-01-01T00:00:00Z/1966-12-31T23:59:59Z"`, string(fields["active-period"]))

	var decoded name.CategorizedName
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, withPeriod, decoded)
	assert.Equal(t, testActivePeriod(), decoded.ActivePeriod)

	// An absent Active Period is omitted, not written as null.
	withoutPeriod := name.MustNewCategorizedName(n, category, optioner.None[time.DateTimeRange]())
	raw, err = json.Marshal(withoutPeriod)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "active-period")

	decoded = name.CategorizedName{}
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, withoutPeriod, decoded)
	assert.False(t, decoded.ActivePeriod.Defined())

	// A present but invalid Active Period fails on decode and leaves the
	// receiver unchanged.
	invalid := []byte(`{"id":"` + testId + `","name":` + mustMarshal(t, n) + `,"category":` + mustMarshal(t, category) + `,"active-period":"1966-12-31T23:59:59Z/1939-01-01T00:00:00Z"}`)

	target := name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}
	err = json.Unmarshal(invalid, &target)
	// The option's own unmarshaler validates the range before the model's
	// Validate runs, so the failure comes from the Date Time Range itself.
	assert.ErrorIs(t, err, time.ErrDateTimeRangeOrder)
	assert.Equal(t, name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}, target)

	// JSON null is a no-op.
	target = name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}
	assert.NoError(t, json.Unmarshal([]byte("null"), &target))
	assert.Equal(t, name.CategorizedName{Id: id.MustParse(testId), Name: n, Category: category}, target)

	// An explicit null is one spelling of absent, not a third state, so it
	// clears a value the receiver already holds.
	nullPeriod := []byte(`{"id":"` + testId + `","name":` + mustMarshal(t, n) + `,"category":` + mustMarshal(t, category) + `,"active-period":null}`)

	target = name.MustNewCategorizedName(n, category, testActivePeriod())
	assert.NoError(t, json.Unmarshal(nullPeriod, &target))
	assert.False(t, target.ActivePeriod.Defined())
}

func mustMarshal(t *testing.T, v any) string {
	t.Helper()

	raw, err := json.Marshal(v)
	assert.NoError(t, err)

	return string(raw)
}
