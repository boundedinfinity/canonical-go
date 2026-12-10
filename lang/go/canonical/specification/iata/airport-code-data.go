package iata

// Source of truth: canonical-entities/docs/specifications/iata/airport-code.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// AirportCodeJSON is the embedded copy of airport-code.json.
//
//go:embed airport-code.json
var AirportCodeJSON []byte

// AirportCodes holds every assignment in the embedded snapshot, in file order.
var AirportCodes = loadAirportCodes()

type airportCodeRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func loadAirportCodes() []AirportCode {
	var rows []airportCodeRow

	if err := json.Unmarshal(AirportCodeJSON, &rows); err != nil {
		panic(fmt.Errorf("iata: loading airport-code.json: %w", err))
	}

	codes := make([]AirportCode, len(rows))

	for i, row := range rows {
		codes[i] = AirportCode{Id: id.Random(), Code: row.Code, AirportName: row.Name}
	}

	return codes
}
