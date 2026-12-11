package country_test

import (
	"encoding/json"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/location/country"
	cc "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/commonwealth-sport/country-code"
	iso_3166 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166"
	iso_3166_2 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-3166-2"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
)

const testId = "b5a5b96c-5955-44c4-8d53-2c7fd1090a02"

func usCode() iso_3166.ISO3166 {
	return iso_3166.ISO3166{Alpha2Code: "US", Alpha3Code: "USA", NumericCode: "840", ShortName: "United States of America", Independent: true}
}

func england() cc.CountryCode {
	return cc.MustNew("ENG", "England")
}

func validCountry(fn func(*country.Country)) country.Country {
	c := country.Country{Id: id.MustParse(testId), Name: optioner.Some("United States")}
	fn(&c)
	return c
}

func Test_Country_Validate(t *testing.T) {
	tcs := []struct {
		name  string
		input country.Country
		errs  []error
	}{
		{name: "name only", input: validCountry(func(*country.Country) {})},
		{name: "all fields", input: validCountry(func(c *country.Country) {
			c.Aliases = optioner.Some([]string{"USA"})
			c.ISO3166 = optioner.Some(usCode())
			c.Commonwealth = optioner.Some(england())
		})},
		{name: "iso only", input: validCountry(func(c *country.Country) {
			c.Name = optioner.None[string]()
			c.ISO3166 = optioner.Some(usCode())
		})},
		{name: "empty", input: validCountry(func(c *country.Country) { c.Name = optioner.None[string]() }), errs: []error{country.ErrRequired}},
		{name: "name empty", input: validCountry(func(c *country.Country) { c.Name = optioner.Some("") }), errs: []error{country.ErrName}},
		{name: "name too long", input: validCountry(func(c *country.Country) { c.Name = optioner.Some(strings.Repeat("a", 101)) }), errs: []error{country.ErrName}},
		{name: "aliases empty", input: validCountry(func(c *country.Country) { c.Aliases = optioner.Some([]string{}) }), errs: []error{country.ErrAliases}},
		{name: "alias repeated", input: validCountry(func(c *country.Country) { c.Aliases = optioner.Some([]string{"USA", "USA"}) }), errs: []error{country.ErrAliases}},
		{name: "iso invalid", input: validCountry(func(c *country.Country) { c.ISO3166 = optioner.Some(iso_3166.ISO3166{Alpha2Code: "us"}) }), errs: []error{country.ErrISO3166}},
		{name: "commonwealth invalid", input: validCountry(func(c *country.Country) { c.Commonwealth = optioner.Some(cc.CountryCode{Code: "eng"}) }), errs: []error{country.ErrCommonwealth, cc.ErrCode}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, country.ErrInvalid)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_Country_JSON(t *testing.T) {
	actual := validCountry(func(c *country.Country) { c.ISO3166 = optioner.Some(usCode()) })

	raw, err := json.Marshal(actual)
	assert.NoError(t, err)

	var decoded country.Country
	assert.NoError(t, json.Unmarshal(raw, &decoded))
	assert.Equal(t, actual, decoded)

	assert.ErrorIs(t, json.Unmarshal([]byte(`{"id":"`+testId+`"}`), &decoded), country.ErrRequired)
}

func Test_CountryDto(t *testing.T) {
	actual := validCountry(func(c *country.Country) { c.ISO3166 = optioner.Some(usCode()) })
	dto := actual.ToDto()
	assert.Equal(t, optioner.Some("US"), dto.ISO3166)

	codes := resolve.Func[string, iso_3166.ISO3166](func(key string) (iso_3166.ISO3166, error) { return usCode(), nil })
	model, err := dto.ToModel(codes, nil)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
	assert.Equal(t, dto, model.ToDto())

	_, err = dto.ToModel(nil, nil)
	assert.ErrorIs(t, err, resolve.ErrResolve)
}

func Test_CountrySubdivision_Validate(t *testing.T) {
	us := country.MustNew(optioner.Some("United States"), optioner.None[[]string](), optioner.Some(usCode()), optioner.None[cc.CountryCode]())
	alabama := iso_3166_2.ISO31662{Id: id.Random(), Code: "US-AL", Country: usCode(), Name: "Alabama"}

	valid := func(fn func(*country.CountrySubdivision)) country.CountrySubdivision {
		s := country.CountrySubdivision{Id: id.MustParse(testId), Name: optioner.Some("Alabama"), Country: us}
		fn(&s)
		return s
	}

	tcs := []struct {
		name  string
		input country.CountrySubdivision
		errs  []error
	}{
		{name: "name and country", input: valid(func(*country.CountrySubdivision) {})},
		{name: "all fields", input: valid(func(s *country.CountrySubdivision) {
			s.Aliases = optioner.Some([]string{"AL"})
			s.SubdivisionName = optioner.Some("State")
			s.ISO31662 = optioner.Some(alabama)
		})},
		{name: "no name aliases or iso", input: valid(func(s *country.CountrySubdivision) {
			s.Name = optioner.None[string]()
		}), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrRequired}},
		{name: "country missing", input: valid(func(s *country.CountrySubdivision) { s.Country = country.Country{} }), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrCountry}},
		{name: "name empty", input: valid(func(s *country.CountrySubdivision) { s.Name = optioner.Some("") }), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrName}},
		{name: "aliases empty", input: valid(func(s *country.CountrySubdivision) { s.Aliases = optioner.Some([]string{}) }), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrAliases}},
		{name: "subdivision name too long", input: valid(func(s *country.CountrySubdivision) { s.SubdivisionName = optioner.Some(strings.Repeat("a", 51)) }), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrSubdivisionName}},
		{name: "iso country differs", input: valid(func(s *country.CountrySubdivision) {
			other := iso_3166_2.ISO31662{Id: id.Random(), Code: "DE-BY", Country: iso_3166.ISO3166{Alpha2Code: "DE", Alpha3Code: "DEU", NumericCode: "276", ShortName: "Germany", Independent: true}, Name: "Bavaria"}
			s.ISO31662 = optioner.Some(other)
		}), errs: []error{country.ErrInvalidCountrySubdivision, country.ErrISO31662}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			err := tc.input.Validate()

			if len(tc.errs) > 0 {
				assert.ErrorIs(tt, err, country.ErrInvalidCountrySubdivision)
				for _, e := range tc.errs {
					assert.ErrorIs(tt, err, e)
				}
				return
			}

			assert.NoError(tt, err)
		})
	}
}

func Test_CountrySubdivisionDto(t *testing.T) {
	us := country.MustNew(optioner.Some("United States"), optioner.None[[]string](), optioner.Some(usCode()), optioner.None[cc.CountryCode]())
	alabama := iso_3166_2.ISO31662{Id: id.Random(), Code: "US-AL", Country: usCode(), Name: "Alabama"}
	actual := country.MustNewCountrySubdivision(optioner.Some("Alabama"), optioner.None[[]string](), optioner.None[string](), us, optioner.Some(alabama))

	dto := actual.ToDto()
	assert.Equal(t, us.Id, dto.Country)
	assert.Equal(t, optioner.Some(alabama.Id), dto.ISO31662)

	countries := resolve.Func[id.ID, country.Country](func(key id.ID) (country.Country, error) { return us, nil })
	entries := resolve.Func[id.ID, iso_3166_2.ISO31662](func(key id.ID) (iso_3166_2.ISO31662, error) { return alabama, nil })

	model, err := dto.ToModel(countries, entries)
	assert.NoError(t, err)
	assert.Equal(t, actual, model)
}
