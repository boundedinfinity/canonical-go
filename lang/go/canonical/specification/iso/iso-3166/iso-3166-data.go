package iso_3166

// Source of truth: canonical-entities/docs/specifications/iso/iso-3166.md

import (
	"encoding/json"
	"fmt"
	"strings"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISO3166JSON is the embedded copy of iso-3166-1.json.
//
//go:embed iso-3166-1.json
var ISO3166JSON []byte

// ISO3166s is every ISO 3166-1 entry, in file order.
var ISO3166s = loadISO3166s()

// CountryCodes exposes the entries with lookups, and is the resolver for the
// alpha-2 code used by Country and ISO 3166-2.
var CountryCodes = NewISO3166List(ISO3166s)

var (
	iso3166ByAlpha2 = CountryCodes.byAlpha2
	alpha3Codes     = codesBy(ISO3166s, func(entry ISO3166) string { return entry.Alpha3Code })
	numericCodes    = codesBy(ISO3166s, func(entry ISO3166) string { return entry.NumericCode })
)

// ErrNotFound is returned by Resolve and Get when no entry matches.
var ErrNotFound = errorer.New("not found")

// iso3166Row mirrors one element of iso-3166-1.json, which has no id.
type iso3166Row struct {
	Alpha2      string `json:"alpha-2"`
	Alpha3      string `json:"alpha-3"`
	Numeric     string `json:"numeric"`
	Name        string `json:"name"`
	FullName    string `json:"full-name"`
	Independent bool   `json:"independent"`
	Reference   string `json:"reference"`
}

func loadISO3166s() []ISO3166 {
	var rows []iso3166Row

	if err := json.Unmarshal(ISO3166JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_3166: loading iso-3166-1.json: %w", err))
	}

	entries := make([]ISO3166, len(rows))

	for i, row := range rows {
		entries[i] = ISO3166{
			Id:          id.Random(),
			Alpha2Code:  row.Alpha2,
			Alpha3Code:  row.Alpha3,
			NumericCode: row.Numeric,
			ShortName:   row.Name,
			FullName:    optioner.OfZero(row.FullName),
			Independent: row.Independent,
		}
	}

	return entries
}

func codesBy(entries []ISO3166, key func(ISO3166) string) map[string]bool {
	codes := make(map[string]bool, len(entries))

	for _, entry := range entries {
		codes[key(entry)] = true
	}

	return codes
}

// ISO3166List is a set of ISO 3166-1 entries with lookups. Every lookup
// ignores case.
type ISO3166List struct {
	all       []ISO3166
	byAlpha2  map[string]int
	byAlpha3  map[string]int
	byNumeric map[string]int
}

// NewISO3166List indexes entries by alpha-2, alpha-3 and numeric code.
func NewISO3166List(entries []ISO3166) ISO3166List {
	list := ISO3166List{
		all:       entries,
		byAlpha2:  make(map[string]int, len(entries)),
		byAlpha3:  make(map[string]int, len(entries)),
		byNumeric: make(map[string]int, len(entries)),
	}

	for i, entry := range entries {
		list.byAlpha2[entry.Alpha2Code] = i
		list.byAlpha3[entry.Alpha3Code] = i
		list.byNumeric[entry.NumericCode] = i
	}

	return list
}

// All returns every entry, in file order.
func (this ISO3166List) All() []ISO3166 {
	entries := make([]ISO3166, len(this.all))
	copy(entries, this.all)
	return entries
}

// Get returns the entry whose alpha-2, alpha-3 or numeric code equals term.
func (this ISO3166List) Get(term string) (ISO3166, bool) {
	term = strings.ToUpper(term)

	for _, index := range []map[string]int{this.byAlpha2, this.byAlpha3, this.byNumeric} {
		if i, ok := index[term]; ok {
			return this.all[i], true
		}
	}

	return ISO3166{}, false
}

// Resolve implements resolve.Resolver[string, ISO3166] by alpha-2 code.
func (this ISO3166List) Resolve(alpha2 string) (ISO3166, error) {
	if entry, ok := this.Get(alpha2); ok && entry.Alpha2Code == strings.ToUpper(alpha2) {
		return entry, nil
	}

	return ISO3166{}, fmt.Errorf("%w: %q", ErrNotFound, alpha2)
}
