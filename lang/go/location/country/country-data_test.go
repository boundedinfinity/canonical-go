package country_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/location/country"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/idiomatic/stringer"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// countryData is the source of truth for the country data set.
const countryData = "../../../../domain-model/location/country/country.json"

func readCountryData(t *testing.T) []byte {
	t.Helper()

	data, err := os.ReadFile(countryData)
	require.NoError(t, err)
	return data
}

// loadCountries collects every DTO LoadCountries streams from data and
// converts each to a Country with the ISO 3166 data set.
func loadCountries(t *testing.T) []country.Country {
	t.Helper()

	stream, errs := country.LoadCountries(context.Background(), readCountryData(t))
	var countries []country.Country

	for dto := range stream {
		c, err := dto.ToModel(iso3166.CountryCodes)
		require.NoError(t, err, dto.Name)
		countries = append(countries, c)
	}

	require.NoError(t, <-errs)
	return countries
}

func Test_LoadCountries(t *testing.T) {
	countries := loadCountries(t)

	assert.Len(t, countries, len(iso3166.CountryCodes.All()), "one country per ISO country code")
	assert.Equal(t, "Afghanistan", countries[0].Name)
	assert.Equal(t, "Åland Islands", countries[1].Name, "sorted ignoring diacritics")
	assert.Equal(t, id.MustParse("9a79ea82-d905-46f0-a87d-bcec929262d6"), countries[1].Id, "Ids come from the data")

	t.Run("sorted by name", func(tt *testing.T) {
		for i := 1; i < len(countries); i++ {
			assert.LessOrEqual(tt, strings.ToLower(stringer.RemoveDiacritics(countries[i-1].Name)),
				strings.ToLower(stringer.RemoveDiacritics(countries[i].Name)))
		}
	})

	t.Run("ids, names, and codes are unique", func(tt *testing.T) {
		ids := map[id.ID]bool{}
		names := map[string]bool{}
		codes := map[string]bool{}

		for _, c := range countries {
			assert.False(tt, ids[c.Id], "duplicate id %v", c.Id)
			assert.False(tt, names[c.Name], "duplicate name %q", c.Name)
			assert.False(tt, codes[c.Iso3166.Alpha2], "duplicate code %q", c.Iso3166.Alpha2)
			ids[c.Id], names[c.Name], codes[c.Iso3166.Alpha2] = true, true, true
		}
	})

	t.Run("no search term is shared", func(tt *testing.T) {
		owners := map[string]string{}

		for _, c := range countries {
			terms := []string{c.Name, c.Iso3166.Name, c.Iso3166.Alpha2, c.Iso3166.Alpha3, strings.TrimLeft(c.Iso3166.Numeric, "0")}
			terms = append(terms, c.Aliases.OrElse(nil)...)

			for _, term := range terms {
				key := strings.ToLower(stringer.RemoveDiacritics(term))

				if owner, ok := owners[key]; ok && owner != c.Iso3166.Alpha2 {
					tt.Errorf("%q is a search term of %s and %s", term, owner, c.Iso3166.Alpha2)
				}

				owners[key] = c.Iso3166.Alpha2
			}
		}
	})
}

func Test_LoadCountries_canceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	stream, errs := country.LoadCountries(ctx, readCountryData(t))

	<-stream
	cancel()

	for range stream {
	}

	assert.ErrorIs(t, <-errs, context.Canceled)
}

func Test_LoadCountries_bad_data(t *testing.T) {
	tcs := []struct {
		name string
		data string
		err  error
	}{
		{name: "not JSON", data: `nope`},
		{name: "not an array", data: `{}`},
		{name: "invalid entry", data: `[{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"","iso-3166":"KR"}]`, err: country.ErrName},
		{name: "truncated", data: `[{"id":"b12e7628-35b0-4ae5-b2d9-0f34f4828229","name":"n","iso-3166":"KR"}`},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			stream, errs := country.LoadCountries(context.Background(), []byte(tc.data))

			for range stream {
			}

			err := <-errs
			assert.Error(tt, err)

			if tc.err != nil {
				assert.ErrorIs(tt, err, tc.err)
			}
		})
	}
}
