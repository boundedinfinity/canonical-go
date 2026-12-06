package country

// Source of truth: the ## Lookup section of
// domain-model/location/country/country.md

import (
	"slices"
	"strings"

	"github.com/boundedinfinity/go-commoner/idiomatic/stringer"
)

// CountryList is a set of Countries with the lookups from the spec. Every
// lookup ignores case and diacritics.
type CountryList struct {
	all     []Country
	byName  map[string]int
	byIso   map[string]int
	byAlias map[string]int
}

// NewCountryList indexes countries for lookup, keeping their order. If a
// search term belongs to more than one country (which the spec's data rules
// forbid), the first of them wins.
func NewCountryList(countries []Country) CountryList {
	list := CountryList{
		all:     slices.Clone(countries),
		byName:  map[string]int{},
		byIso:   map[string]int{},
		byAlias: map[string]int{},
	}

	add := func(index map[string]int, term string, i int) {
		if _, ok := index[term]; !ok {
			index[term] = i
		}
	}

	for i, country := range list.all {
		add(list.byName, searchKey(country.Name), i)

		for _, term := range isoTerms(country) {
			add(list.byIso, term, i)
		}

		for _, alias := range country.Aliases.OrElse(nil) {
			add(list.byAlias, searchKey(alias), i)
		}
	}

	return list
}

// All returns every country, in the order given to NewCountryList.
func (this CountryList) All() []Country {
	return slices.Clone(this.all)
}

// Get returns the single country with a search term equal to term. It checks
// Name first, then the Iso3166 Name, Alpha2, Alpha3, and Numeric, then
// Aliases. A numeric term also matches without its leading zeros, so "4" and
// "004" both find Afghanistan.
func (this CountryList) Get(term string) (Country, bool) {
	key := searchKey(term)

	if i, ok := this.byName[key]; ok {
		return this.all[i], true
	}

	if i, ok := this.byIso[key]; ok {
		return this.all[i], true
	}

	if i, ok := this.byIso[strings.TrimLeft(key, "0")]; ok {
		return this.all[i], true
	}

	if i, ok := this.byAlias[key]; ok {
		return this.all[i], true
	}

	return Country{}, false
}

// Find returns the result of Get if there is one. Otherwise it returns every
// country with a search term that contains term, in list order. It may return
// several countries, or none.
func (this CountryList) Find(term string) []Country {
	if country, ok := this.Get(term); ok {
		return []Country{country}
	}

	key := searchKey(term)
	var found []Country

	for _, country := range this.all {
		if slices.ContainsFunc(searchTerms(country), func(t string) bool { return strings.Contains(t, key) }) {
			found = append(found, country)
		}
	}

	return found
}

// searchKey is the lookup key for a term: diacritics removed, lowercase.
func searchKey(term string) string {
	return strings.ToLower(stringer.RemoveDiacritics(term))
}

// isoTerms returns the search keys from a country's Iso3166: its Name,
// Alpha2, Alpha3, and Numeric without leading zeros.
func isoTerms(country Country) []string {
	return []string{
		searchKey(country.Iso3166.Name),
		searchKey(country.Iso3166.Alpha2),
		searchKey(country.Iso3166.Alpha3),
		strings.TrimLeft(country.Iso3166.Numeric, "0"),
	}
}

// searchTerms returns the search keys of a country, with Numeric as written
// (leading zeros kept), for Find's partial matching.
func searchTerms(country Country) []string {
	terms := []string{
		searchKey(country.Name),
		searchKey(country.Iso3166.Name),
		searchKey(country.Iso3166.Alpha2),
		searchKey(country.Iso3166.Alpha3),
		country.Iso3166.Numeric,
	}

	for _, alias := range country.Aliases.OrElse(nil) {
		terms = append(terms, searchKey(alias))
	}

	return terms
}
