package iso_639

// Source of truth: the ## Notes section of
// canonical-entities/docs/specifications/iso/iso-639.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ISO639JSON is the embedded copy of iso-639.json: the languages from the
	// SIL code table with their Set 1, Set 2, and Set 3 codes.
	//go:embed iso-639.json
	ISO639JSON []byte

	// ISO639Languages holds every language in the embedded data, in file
	// order.
	ISO639Languages = mustLoadISO639Languages()

	// iso639Set3Codes is the set of the file's set-3 values, which Validate
	// uses to check Set3Code.
	iso639Set3Codes = indexISO639Set3Codes(ISO639Languages)
)

// iso639Row mirrors one element of iso-639.json, which has no id and uses the
// short keys set-3, set-2b, set-2t, and set-1.
type iso639Row struct {
	Set3  string `json:"set-3"`
	Set2B string `json:"set-2b"`
	Set2T string `json:"set-2t"`
	Set1  string `json:"set-1"`
	Scope string `json:"scope"`
	Type  string `json:"type"`
	Name  string `json:"name"`
}

// mustLoadISO639Languages decodes the embedded rows and gives each one a new
// ID. It does not validate the rows: the package tests check them, and
// validating ~7900 rows on load would only repeat the data test.
func mustLoadISO639Languages() []ISO639 {
	var rows []iso639Row

	if err := json.Unmarshal(ISO639JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_639: loading iso-639.json: %w", err))
	}

	languages := make([]ISO639, len(rows))

	for i, row := range rows {
		languages[i] = ISO639{
			Id:                    id.Random(),
			Set3Code:              row.Set3,
			Set2BibliographicCode: optioner.OfZero(row.Set2B),
			Set2TerminologyCode:   optioner.OfZero(row.Set2T),
			Set1Code:              optioner.OfZero(row.Set1),
			Scope:                 row.Scope,
			Type:                  row.Type,
			Name:                  row.Name,
		}
	}

	return languages
}

// indexISO639Set3Codes returns the set of set-3 codes in languages.
func indexISO639Set3Codes(languages []ISO639) map[string]struct{} {
	codes := make(map[string]struct{}, len(languages))

	for _, language := range languages {
		codes[language.Set3Code] = struct{}{}
	}

	return codes
}
