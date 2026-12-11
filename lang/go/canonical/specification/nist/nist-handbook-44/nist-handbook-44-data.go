package nist_handbook_44

// Source of truth: the data file linked from
// canonical-entities/docs/specifications/nist/nist-handbook-44.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// NISTHandbook44JSON is the embedded copy of nist-handbook-44.json: the
	// units of NIST Handbook 44, Appendix C, as a JSON array of rows.
	//go:embed nist-handbook-44.json
	NISTHandbook44JSON []byte

	// NISTHandbook44s holds every unit in the embedded data, in file order.
	NISTHandbook44s, nistHandbook44ByName = loadNISTHandbook44s()
)

// nistHandbook44Row mirrors one element of nist-handbook-44.json. The file has
// no IDs; each Unit gets a new one when the data loads.
type nistHandbook44Row struct {
	Name          string   `json:"name"`
	Aliases       []string `json:"aliases"`
	Abbreviations []string `json:"abbreviations"`
	Quantity      string   `json:"quantity"`
	System        string   `json:"system"`
	SIValue       *float64 `json:"si-value"`
	SIRatio       *string  `json:"si-ratio"`
}

// loadNISTHandbook44s decodes the embedded rows into Units, in file order, and
// indexes them by Name, which is unique across the data set. The data is
// checked by the package tests, so a failure here is a bug in the embedded
// data.
func loadNISTHandbook44s() ([]NISTHandbook44, map[string]NISTHandbook44) {
	var rows []nistHandbook44Row

	if err := json.Unmarshal(NISTHandbook44JSON, &rows); err != nil {
		panic(fmt.Errorf("nist_handbook_44: loading nist-handbook-44.json: %w", err))
	}

	units := make([]NISTHandbook44, len(rows))
	byName := make(map[string]NISTHandbook44, len(rows))

	for i, row := range rows {
		unit := NISTHandbook44{
			Id:            id.Random(),
			Name:          row.Name,
			Aliases:       optioner.OfSlice(row.Aliases),
			Abbreviations: optioner.OfSlice(row.Abbreviations),
			Quantity:      row.Quantity,
			System:        row.System,
			SIValue:       optioner.OfPtr(row.SIValue),
			SIRatio:       optioner.OfPtr(row.SIRatio),
		}

		units[i] = unit
		byName[unit.Name] = unit
	}

	return units, byName
}
