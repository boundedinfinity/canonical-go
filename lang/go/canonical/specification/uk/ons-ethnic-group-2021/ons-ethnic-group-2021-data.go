package ons_ethnic_group_2021

// Source of truth: the ## References section of
// canonical-entities/docs/specifications/uk/ons-ethnic-group-2021.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

var (
	// ONSEthnicGroup2021JSON is the embedded copy of
	// ons-ethnic-group-2021.json: the 19 groups, with each one's code, name,
	// group-code and group-name.
	//go:embed ons-ethnic-group-2021.json
	ONSEthnicGroup2021JSON []byte

	onseRows = mustLoadONSERows()

	// onseEntries is the data file indexed by code, which validation compares
	// a name and group against.
	onseEntries = indexONSEEntries(onseRows)

	// ONSEthnicGroup2021s holds every group in the embedded data, in file
	// order.
	ONSEthnicGroup2021s = loadONSEthnicGroup2021s(onseRows)
)

// onseRow mirrors one entry in ons-ethnic-group-2021.json, which has no id.
type onseRow struct {
	Code      int    `json:"code"`
	Name      string `json:"name"`
	GroupCode int    `json:"group-code"`
	GroupName string `json:"group-name"`
}

// onseEntry is a data file entry as validation compares it.
type onseEntry struct {
	Name      string
	GroupCode int
	GroupName string
}

// mustLoadONSERows decodes the embedded data. The data is checked by the
// package tests, so a failure here is a bug in the embedded file.
func mustLoadONSERows() []onseRow {
	var rows []onseRow

	if err := json.Unmarshal(ONSEthnicGroup2021JSON, &rows); err != nil {
		panic(fmt.Errorf("ons_ethnic_group_2021: loading ons-ethnic-group-2021.json: %w", err))
	}

	return rows
}

// indexONSEEntries indexes the data file by code.
func indexONSEEntries(rows []onseRow) map[int]onseEntry {
	index := make(map[int]onseEntry, len(rows))

	for _, row := range rows {
		index[row.Code] = onseEntry{
			Name:      row.Name,
			GroupCode: row.GroupCode,
			GroupName: row.GroupName,
		}
	}

	return index
}

// loadONSEthnicGroup2021s builds (and validates) one group for each row,
// generating an ID per row since the data file has none. onseEntries must
// already be initialized; it is declared before this variable so that it is.
func loadONSEthnicGroup2021s(rows []onseRow) []ONSEthnicGroup2021 {
	groups := make([]ONSEthnicGroup2021, len(rows))

	for i, row := range rows {
		group := ONSEthnicGroup2021{
			Id:        id.Random(),
			Code:      row.Code,
			Name:      row.Name,
			GroupCode: row.GroupCode,
			GroupName: row.GroupName,
		}

		if err := group.Validate(); err != nil {
			panic(fmt.Errorf("ons_ethnic_group_2021: loading ons-ethnic-group-2021.json: %w", err))
		}

		groups[i] = group
	}

	return groups
}
