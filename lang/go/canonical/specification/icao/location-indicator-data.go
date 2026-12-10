package icao

// Source of truth: canonical-entities/docs/specifications/icao/location-indicator.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// LocationIndicatorJSON is the embedded copy of location-indicator.json.
//
//go:embed location-indicator.json
var LocationIndicatorJSON []byte

// LocationIndicators holds every assignment in the embedded snapshot, in file order.
var LocationIndicators = loadLocationIndicators()

type airportCodeRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

func loadLocationIndicators() []LocationIndicator {
	var rows []airportCodeRow

	if err := json.Unmarshal(LocationIndicatorJSON, &rows); err != nil {
		panic(fmt.Errorf("icao: loading location-indicator.json: %w", err))
	}

	codes := make([]LocationIndicator, len(rows))

	for i, row := range rows {
		codes[i] = LocationIndicator{Id: id.Random(), Code: row.Code, AirportName: row.Name}
	}

	return codes
}
