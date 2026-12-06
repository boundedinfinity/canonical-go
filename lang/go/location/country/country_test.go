package country_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/location/country"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func korea(t *testing.T) iso3166.CountryCode {
	t.Helper()

	code, ok := iso3166.CountryCodes.Get("KR")
	require.True(t, ok)
	return code
}

func Test_New(t *testing.T) {
	kr := korea(t)

	tcs := []struct {
		name    string
		cname   string
		aliases []string
		iso     iso3166.CountryCode
		errs    []error
	}{
		{name: "name only", cname: "Republic of Korea", iso: kr},
		{name: "with aliases", cname: "Republic of Korea", aliases: []string{"South Korea", "ROK"}, iso: kr},
		{name: "empty aliases is absent", cname: "n", aliases: []string{}, iso: kr},
		{name: "name min", cname: "a", iso: kr},
		{name: "name max counts runes", cname: strings.Repeat("é", 100), iso: kr},
		{name: "name empty", cname: "", iso: kr, errs: []error{country.ErrName}},
		{name: "name too long", cname: strings.Repeat("a", 101), iso: kr, errs: []error{country.ErrName}},
		{name: "alias max counts runes", cname: "n", aliases: []string{strings.Repeat("é", 100)}, iso: kr},
		{name: "alias empty", cname: "n", aliases: []string{""}, iso: kr, errs: []error{country.ErrAliases}},
		{name: "alias too long", cname: "n", aliases: []string{strings.Repeat("a", 101)}, iso: kr, errs: []error{country.ErrAliases}},
		{name: "bad alias after good", cname: "n", aliases: []string{"ok", ""}, iso: kr, errs: []error{country.ErrAliases}},
		{name: "missing country code", cname: "n", errs: []error{country.ErrIso3166, iso3166.ErrInvalidCountryCode}},
		{name: "reports every failure", cname: "", aliases: []string{""}, errs: []error{country.ErrName, country.ErrAliases, country.ErrIso3166}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			actual, err := country.New(tc.cname, tc.aliases, tc.iso)

			if len(tc.errs) == 0 {
				require.NoError(tt, err)
				assert.False(tt, actual.Id.IsZero())
				assert.Equal(tt, tc.cname, actual.Name)
				assert.Equal(tt, optioner.OfSlice(tc.aliases), actual.Aliases)
				assert.Equal(tt, tc.iso, actual.Iso3166)
				return
			}

			assert.ErrorIs(tt, err, country.ErrInvalid)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}

			assert.Panics(tt, func() { country.MustNew(tc.cname, tc.aliases, tc.iso) })
		})
	}
}

func Test_Validate(t *testing.T) {
	valid := country.MustNew("Republic of Korea", []string{"South Korea"}, korea(t))

	tcs := []struct {
		name   string
		mutate func(*country.Country)
		errs   []error
	}{
		{name: "valid", mutate: func(*country.Country) {}},
		{name: "zero id", mutate: func(c *country.Country) { c.Id = id.ID{} }, errs: []error{country.ErrId}},
		{name: "present but empty aliases", mutate: func(c *country.Country) { c.Aliases = optioner.Some([]string{}) }, errs: []error{country.ErrAliases}},
		{name: "invalid country code", mutate: func(c *country.Country) { c.Iso3166.Alpha2 = "kr" }, errs: []error{country.ErrIso3166, iso3166.ErrAlpha2}},
	}

	for _, tc := range tcs {
		t.Run(tc.name, func(tt *testing.T) {
			c := valid
			tc.mutate(&c)
			err := c.Validate()

			if len(tc.errs) == 0 {
				assert.NoError(tt, err)
				return
			}

			assert.ErrorIs(tt, err, country.ErrInvalid)

			for _, expected := range tc.errs {
				assert.ErrorIs(tt, err, expected)
			}
		})
	}
}

func Test_JSON(t *testing.T) {
	original := country.MustNew("Republic of Korea", []string{"South Korea"}, korea(t))

	data, err := json.Marshal(original)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"iso-3166":{"alpha-2":"KR"`)

	var decoded country.Country
	require.NoError(t, json.Unmarshal(data, &decoded))
	assert.Equal(t, original, decoded)

	noAliases := country.MustNew("Republic of Korea", nil, korea(t))
	data, err = json.Marshal(noAliases)
	require.NoError(t, err)
	assert.NotContains(t, string(data), "aliases", "an absent option is omitted")

	t.Run("null is a no-op", func(tt *testing.T) {
		kept := original
		require.NoError(tt, json.Unmarshal([]byte("null"), &kept))
		assert.Equal(tt, original, kept)
	})

	t.Run("invalid leaves the receiver untouched", func(tt *testing.T) {
		kept := original
		bad := strings.Replace(string(data), `"name":"Republic of Korea"`, `"name":""`, 1)
		assert.ErrorIs(tt, json.Unmarshal([]byte(bad), &kept), country.ErrName)
		assert.Equal(tt, original, kept)
	})

	t.Run("malformed", func(tt *testing.T) {
		var c country.Country
		assert.Error(tt, json.Unmarshal([]byte(`{"name":1}`), &c))
	})
}
