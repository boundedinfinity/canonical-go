package country_test

import (
	"strings"
	"testing"

	"github.com/boundedinfinity/canonical-go/lang/go/location/country"
	iso3166 "github.com/boundedinfinity/canonical-go/lang/go/specification/iso/iso-3166"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_CountryList_Get(t *testing.T) {
	list := country.NewCountryList(loadCountries(t))

	tcs := []struct {
		term     string
		expected string
	}{
		{term: "Republic of Korea", expected: "KR"},
		{term: "republic of korea", expected: "KR"},
		{term: "South Korea", expected: "KR"},
		{term: "Korea, Republic of", expected: "KR"},
		{term: "Korea, Democratic People's Republic of", expected: "KP"},
		{term: "kr", expected: "KR"},
		{term: "KOR", expected: "KR"},
		{term: "410", expected: "KR"},
		{term: "004", expected: "AF"},
		{term: "4", expected: "AF"},
		{term: "Åland Islands", expected: "AX"},
		{term: "aland islands", expected: "AX"},
		{term: "Turkiye", expected: "TR"},
		{term: "Curacao", expected: "CW"},
		{term: "Cambodia", expected: "KH"},
		{term: "Colombia", expected: "CO"},
		{term: "Croatia", expected: "HR"},
		{term: "Samoa", expected: "WS"},
		{term: "Congo", expected: "CG"},
	}

	for _, tc := range tcs {
		t.Run(tc.term, func(tt *testing.T) {
			actual, ok := list.Get(tc.term)
			require.True(tt, ok)
			assert.Equal(tt, tc.expected, actual.Iso3166.Alpha2)
		})
	}

	for _, term := range []string{"", "Korea", "Atlantis", "0", "999"} {
		t.Run("not found "+term, func(tt *testing.T) {
			_, ok := list.Get(term)
			assert.False(tt, ok)
		})
	}
}

func Test_CountryList_Find(t *testing.T) {
	list := country.NewCountryList(loadCountries(t))

	codes := func(countries []country.Country) []string {
		var out []string

		for _, c := range countries {
			out = append(out, c.Iso3166.Alpha2)
		}

		return out
	}

	assert.Equal(t, []string{"KR"}, codes(list.Find("south korea")), "an exact match returns only that country")
	assert.ElementsMatch(t, []string{"KP", "KR"}, codes(list.Find("korea")), "partial matches")
	assert.Contains(t, codes(list.Find("aland")), "AX", "partial matches ignore diacritics")
	assert.Empty(t, list.Find("atlantis"))
}

func Test_CountryList_every_term(t *testing.T) {
	countries := loadCountries(t)
	list := country.NewCountryList(countries)
	assert.Equal(t, countries, list.All())

	for _, c := range countries {
		terms := []string{c.Name, c.Iso3166.Name, c.Iso3166.Alpha2, c.Iso3166.Alpha3, c.Iso3166.Numeric}
		terms = append(terms, c.Aliases.OrElse(nil)...)

		for _, term := range terms {
			got, ok := list.Get(term)

			if assert.True(t, ok, term) {
				assert.Equal(t, c.Id, got.Id, "Get(%q)", term)
			}

			found := list.Find(strings.ToUpper(term))

			if assert.Len(t, found, 1, "Find(%q)", term) {
				assert.Equal(t, c.Id, found[0].Id, "Find(%q)", term)
			}
		}
	}
}

func Test_CountryList_precedence(t *testing.T) {
	kr, _ := iso3166.CountryCodes.Get("KR")
	kp, _ := iso3166.CountryCodes.Get("KP")
	us, _ := iso3166.CountryCodes.Get("US")

	// Each country's name or alias collides with another's term.
	byAlias := country.MustNew("Alias Holder", []string{"Korea"}, kp)
	byName := country.MustNew("Korea", nil, kr)
	isoAlias := country.MustNew("States", []string{"KOR"}, us)
	first := country.MustNew("Shared", nil, us)
	second := country.MustNew("Shared", nil, kp)

	list := country.NewCountryList([]country.Country{byAlias, byName, isoAlias, first, second})

	got, _ := list.Get("Korea")
	assert.Equal(t, byName.Id, got.Id, "Name beats Aliases")

	got, _ = list.Get("KOR")
	assert.Equal(t, byName.Id, got.Id, "Iso3166 beats Aliases")

	got, _ = list.Get("Shared")
	assert.Equal(t, first.Id, got.Id, "the first country wins a tie")

	assert.Empty(t, country.NewCountryList(nil).Find("a"))
}
