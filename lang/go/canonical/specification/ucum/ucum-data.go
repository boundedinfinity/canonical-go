package ucum

// Source of truth: the data file linked from
// canonical-entities/docs/specifications/ucum/ucum.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// UCUMJSON is the embedded copy of ucum.json: the UCUM units, as a JSON
	// array of rows.
	//go:embed ucum.json
	UCUMJSON []byte

	// UCUMs holds every unit in the embedded data, in file order.
	UCUMs, ucumByCode = loadUCUMs()
)

// ucumRow mirrors one element of ucum.json. The file has no IDs; each UCUM
// gets a new one when the data loads.
type ucumRow struct {
	Code                string   `json:"code"`
	CaseInsensitiveCode string   `json:"case-insensitive-code"`
	Name                string   `json:"name"`
	Aliases             []string `json:"aliases"`
	PrintSymbol         *string  `json:"print-symbol"`
	Quantity            string   `json:"quantity"`
	Class               string   `json:"class"`
	Metric              bool     `json:"metric"`
	SIValue             *float64 `json:"si-value"`
	SIRatio             *string  `json:"si-ratio"`
	PiMultiple          *bool    `json:"pi-multiple"`
}

// loadUCUMs decodes the embedded rows into UCUMs, in file order, and indexes
// them by Code, which is unique and case-sensitive across the data set. The
// data is checked by the package tests, so a failure here is a bug in the
// embedded data.
func loadUCUMs() ([]UCUM, map[string]UCUM) {
	var rows []ucumRow

	if err := json.Unmarshal(UCUMJSON, &rows); err != nil {
		panic(fmt.Errorf("ucum: loading ucum.json: %w", err))
	}

	units := make([]UCUM, len(rows))
	byCode := make(map[string]UCUM, len(rows))

	for i, row := range rows {
		unit := UCUM{
			Id:                  id.Random(),
			Code:                row.Code,
			CaseInsensitiveCode: row.CaseInsensitiveCode,
			Name:                row.Name,
			Aliases:             optioner.OfSlice(row.Aliases),
			PrintSymbol:         optioner.OfPtr(row.PrintSymbol),
			Quantity:            row.Quantity,
			Class:               row.Class,
			Metric:              row.Metric,
			SIValue:             optioner.OfPtr(row.SIValue),
			SIRatio:             optioner.OfPtr(row.SIRatio),
			PiMultiple:          optioner.OfPtr(row.PiMultiple),
		}

		units[i] = unit
		byCode[unit.Code] = unit
	}

	return units, byCode
}
