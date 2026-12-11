package passport_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/credential/physical/passport"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/measurement/time"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "0eb3d1f5-4e2b-4b7e-9d6a-1a3c5e7f9b0d"

func sampleCountry() country.Country {
	return country.Country{
		Id:   id.MustParse("6f1c2d3e-4a5b-4c6d-8e7f-9a0b1c2d3e4f"),
		Name: optioner.Some("Canada"),
	}
}

func validPassport(fn func(*passport.Passport)) passport.Passport {
	value := passport.Passport{
		Id:             id.MustParse(testId),
		Number:         "X1234567",
		IssuingCountry: sampleCountry(),
	}

	fn(&value)

	return value
}

func issued() optioner.Option[time.Date] {
	return optioner.Some(time.MustParseDate("2019-03-01"))
}

func expiry() optioner.Option[time.Date] {
	return optioner.Some(time.MustParseDate("2029-03-01"))
}

func Test_Passport_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input passport.Passport
		errs  []error
	}{
		{name: "number and country", input: validPassport(func(*passport.Passport) {})},
		{name: "all fields", input: validPassport(func(l *passport.Passport) {
			l.IssuedDate = issued()
			l.ExpiryDate = expiry()
		})},
		{name: "issued only", input: validPassport(func(l *passport.Passport) { l.IssuedDate = issued() })},
		{name: "expiry only", input: validPassport(func(l *passport.Passport) { l.ExpiryDate = expiry() })},
		{name: "expiry equal to issued", input: validPassport(func(l *passport.Passport) {
			l.IssuedDate = issued()
			l.ExpiryDate = issued()
		})},
		{name: "number empty", input: validPassport(func(l *passport.Passport) { l.Number = "" }), errs: []error{passport.ErrNumber}},
		{name: "number too long", input: validPassport(func(l *passport.Passport) {
			l.Number = strings.Repeat("a", 21)
		}), errs: []error{passport.ErrNumber}},
		{name: "number 20 runes", input: validPassport(func(l *passport.Passport) {
			l.Number = strings.Repeat("é", 20)
		})},
		{name: "country missing", input: validPassport(func(l *passport.Passport) { l.IssuingCountry = country.Country{} }), errs: []error{passport.ErrCountry}},
		{name: "zero id is valid", input: validPassport(func(l *passport.Passport) { l.Id = id.Zero() })},
		{name: "expiry before issued", input: validPassport(func(l *passport.Passport) {
			l.IssuedDate = expiry()
			l.ExpiryDate = issued()
		}), errs: []error{passport.ErrDates}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, passport.ErrInvalid)

				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}

				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Passport_New(t *testing.T) {
	actual, err := passport.New("X1234567", sampleCountry(), issued(), expiry())
	assert.NoError(t, err)
	assert.False(t, actual.Id.IsZero())

	_, err = passport.New("", sampleCountry(), issued(), expiry())
	assert.ErrorIs(t, err, passport.ErrNumber)

	assert.Panics(t, func() {
		passport.MustNew("", sampleCountry(), issued(), expiry())
	})
}

func Test_Passport_JSON_and_DTO(t *testing.T) {
	actual := validPassport(func(l *passport.Passport) {
		l.IssuedDate = issued()
		l.ExpiryDate = expiry()
	})

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var fields map[string]json.RawMessage
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.Contains(t, fields, "number")
	assert.Contains(t, fields, "issuing-country")
	assert.Contains(t, fields, "issued-date")
	assert.Contains(t, fields, "expiry-date")

	var decoded passport.Passport
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	bare := validPassport(func(*passport.Passport) {})

	raw, err = json.Marshal(bare)
	assert.NoError(t, err)

	fields = nil
	assert.NoError(t, json.Unmarshal(raw, &fields))
	assert.NotContains(t, fields, "issued-date")
	assert.NotContains(t, fields, "expiry-date")

	dto := actual.ToDto()
	assert.Equal(t, actual.IssuingCountry.Id, dto.IssuingCountry)

	model, err := dto.ToModel(countryResolver())
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}

func countryResolver() resolve.Resolver[id.ID, country.Country] {
	return resolve.Func[id.ID, country.Country](func(key id.ID) (country.Country, error) {
		value := sampleCountry()
		value.Id = key
		return value, nil
	})
}
