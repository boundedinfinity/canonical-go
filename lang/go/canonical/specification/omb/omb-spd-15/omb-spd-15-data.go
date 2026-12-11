package omb_spd_15

// Source of truth: the ## References section of
// canonical-entities/docs/specifications/omb/omb-spd-15.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

var (
	// OMBSPD15JSON is the embedded copy of omb-spd-15.json: the seven
	// categories, in the directive's order, with their name and definition.
	//go:embed omb-spd-15.json
	OMBSPD15JSON []byte

	ombSPD15Rows = mustLoadOMBSPD15Rows()

	// ombSPD15Definitions maps each category's name to its definition, as the
	// data file writes them.
	ombSPD15Definitions = indexOMBSPD15Definitions(ombSPD15Rows)

	// OMBSPD15s holds every category in the embedded data, in file order.
	OMBSPD15s = loadOMBSPD15s(ombSPD15Rows)
)

// ombSPD15Row mirrors one entry in omb-spd-15.json, which has no id.
type ombSPD15Row struct {
	Name       string `json:"name"`
	Definition string `json:"definition"`
}

// mustLoadOMBSPD15Rows decodes the embedded data. The data is checked by the
// package tests, so a failure here is a bug in the embedded file.
func mustLoadOMBSPD15Rows() []ombSPD15Row {
	var rows []ombSPD15Row

	if err := json.Unmarshal(OMBSPD15JSON, &rows); err != nil {
		panic(fmt.Errorf("omb_spd_15: loading omb-spd-15.json: %w", err))
	}

	return rows
}

// indexOMBSPD15Definitions maps each entry's name to its definition.
func indexOMBSPD15Definitions(rows []ombSPD15Row) map[string]string {
	index := make(map[string]string, len(rows))

	for _, row := range rows {
		index[row.Name] = row.Definition
	}

	return index
}

// loadOMBSPD15s builds (and validates) a category for each row, generating an
// ID per row since the data file has none. ombSPD15Definitions must already be
// initialized; it is declared before this variable so that it is.
func loadOMBSPD15s(rows []ombSPD15Row) []OMBSPD15 {
	categories := make([]OMBSPD15, len(rows))

	for i, row := range rows {
		category := OMBSPD15{
			Id:         id.Random(),
			Name:       row.Name,
			Definition: row.Definition,
		}

		if err := category.Validate(); err != nil {
			panic(fmt.Errorf("omb_spd_15: loading omb-spd-15.json: %w", err))
		}

		categories[i] = category
	}

	return categories
}
