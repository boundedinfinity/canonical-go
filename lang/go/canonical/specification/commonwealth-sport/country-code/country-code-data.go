package country_code

// Source of truth: the reference data linked from
// canonical-entities/docs/specifications/commonwealth-sport/country-code.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

var (
	// CountryCodeJSON is the embedded copy of country-code.json: the reference
	// snapshot of the current associations, as a JSON array of CountryCodeDto
	// without IDs.
	//go:embed country-code.json
	CountryCodeJSON []byte

	// CountryCodes holds every entry in the embedded snapshot, in file order.
	CountryCodes = mustLoadCountryCodes()
)

// countryCodeRow mirrors one element of country-code.json, which has no id.
type countryCodeRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func mustLoadCountryCodes() []CountryCode {
	var rows []countryCodeRow

	if err := json.Unmarshal(CountryCodeJSON, &rows); err != nil {
		panic(fmt.Errorf("country_code: loading country-code.json: %w", err))
	}

	codes := make([]CountryCode, len(rows))

	for i, row := range rows {
		codes[i] = CountryCode{Id: id.Random(), Code: row.Code, Name: row.Name}
	}

	return codes
}
