package uk_weights_and_measures_act_1985

// Source of truth: the data file linked from
// canonical-entities/docs/specifications/uk/uk-weights-and-measures-act-1985.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// UKWeightsAndMeasuresAct1985JSON is the embedded copy of
	// uk-weights-and-measures-act-1985.json: the units of Schedule 1, as a JSON
	// array of rows.
	//go:embed uk-weights-and-measures-act-1985.json
	UKWeightsAndMeasuresAct1985JSON []byte

	// UKWeightsAndMeasuresAct1985s holds every unit in the embedded data, in
	// file order.
	UKWeightsAndMeasuresAct1985s, ukWeightsAndMeasuresAct1985ByName = loadUKWeightsAndMeasuresAct1985s()
)

// ukWeightsAndMeasuresAct1985Row mirrors one element of
// uk-weights-and-measures-act-1985.json. The file has no IDs; each unit gets a
// new one when the data loads.
type ukWeightsAndMeasuresAct1985Row struct {
	Name       string   `json:"name"`
	Aliases    []string `json:"aliases"`
	Definition string   `json:"definition"`
	Quantity   string   `json:"quantity"`
	Part       string   `json:"part"`
	SIValue    *float64 `json:"si-value"`
	SIRatio    *string  `json:"si-ratio"`
}

// loadUKWeightsAndMeasuresAct1985s decodes the embedded rows into units, in
// file order, and indexes them by Name, which is unique across the data set.
// The data is checked by the package tests, so a failure here is a bug in the
// embedded data.
func loadUKWeightsAndMeasuresAct1985s() ([]UKWeightsAndMeasuresAct1985, map[string]UKWeightsAndMeasuresAct1985) {
	var rows []ukWeightsAndMeasuresAct1985Row

	if err := json.Unmarshal(UKWeightsAndMeasuresAct1985JSON, &rows); err != nil {
		panic(fmt.Errorf("uk_weights_and_measures_act_1985: loading uk-weights-and-measures-act-1985.json: %w", err))
	}

	units := make([]UKWeightsAndMeasuresAct1985, len(rows))
	byName := make(map[string]UKWeightsAndMeasuresAct1985, len(rows))

	for i, row := range rows {
		unit := UKWeightsAndMeasuresAct1985{
			Id:         id.Random(),
			Name:       row.Name,
			Aliases:    optioner.OfSlice(row.Aliases),
			Definition: row.Definition,
			Quantity:   row.Quantity,
			Part:       row.Part,
			SIValue:    optioner.OfPtr(row.SIValue),
			SIRatio:    optioner.OfPtr(row.SIRatio),
		}

		units[i] = unit
		byName[unit.Name] = unit
	}

	return units, byName
}
