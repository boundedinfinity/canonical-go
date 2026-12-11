package cdc_race_and_ethnicity

// Source of truth: the ## References section of
// canonical-entities/docs/specifications/cdc/cdc-race-and-ethnicity.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// CDCRaceAndEthnicityJSON is the embedded copy of
	// cdc-race-and-ethnicity.json: the 43 ethnicity codes, with each one's
	// code, name and parent code where it has one, in the code system's order.
	//go:embed cdc-race-and-ethnicity.json
	CDCRaceAndEthnicityJSON []byte

	cdcRows = mustLoadCDCRows()

	// cdcEntries is the data file indexed by code, which validation compares
	// a code, name and parent code against.
	cdcEntries = indexCDCEntries(cdcRows)

	// CDCRaceAndEthnicities holds every ethnicity code in the embedded data,
	// in file order.
	CDCRaceAndEthnicities = loadCDCRaceAndEthnicities(cdcRows)
)

// cdcRow mirrors one entry in cdc-race-and-ethnicity.json, which has no id.
type cdcRow struct {
	Code   string `json:"code"`
	Name   string `json:"name"`
	Parent string `json:"parent"`
}

// cdcEntry is a data file entry with its parent as an optional value.
type cdcEntry struct {
	Name   string
	Parent optioner.Option[string]
}

// mustLoadCDCRows decodes the embedded data. The data is checked by the
// package tests, so a failure here is a bug in the embedded file.
func mustLoadCDCRows() []cdcRow {
	var rows []cdcRow

	if err := json.Unmarshal(CDCRaceAndEthnicityJSON, &rows); err != nil {
		panic(fmt.Errorf("cdc_race_and_ethnicity: loading cdc-race-and-ethnicity.json: %w", err))
	}

	return rows
}

// indexCDCEntries indexes the data file by code. A row with no parent decodes
// with an empty parent, which is not present.
func indexCDCEntries(rows []cdcRow) map[string]cdcEntry {
	index := make(map[string]cdcEntry, len(rows))

	for _, row := range rows {
		index[row.Code] = cdcEntry{
			Name:   row.Name,
			Parent: optioner.OfZero(row.Parent),
		}
	}

	return index
}

// loadCDCRaceAndEthnicities builds (and validates) one code for each row,
// generating an ID per row since the data file has none. cdcEntries must
// already be initialized; it is declared before this variable so that it is.
func loadCDCRaceAndEthnicities(rows []cdcRow) []CDCRaceAndEthnicity {
	codes := make([]CDCRaceAndEthnicity, len(rows))

	for i, row := range rows {
		code := CDCRaceAndEthnicity{
			Id:         id.Random(),
			Code:       row.Code,
			Name:       row.Name,
			ParentCode: optioner.OfZero(row.Parent),
		}

		if err := code.Validate(); err != nil {
			panic(fmt.Errorf("cdc_race_and_ethnicity: loading cdc-race-and-ethnicity.json: %w", err))
		}

		codes[i] = code
	}

	return codes
}
