package hl7_language

// Source of truth: the ## Notes section of
// canonical-entities/docs/specifications/hl7/hl7-language.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

var (
	// HL7LanguageJSON is the embedded copy of hl7-language.json: the codes and
	// their English names, in the value set's order.
	//go:embed hl7-language.json
	HL7LanguageJSON []byte

	// hl7LanguageData holds the loaded data, indexed by code.
	hl7LanguageData = mustLoadHL7Languages()

	// HL7Languages holds every HL7Language in the embedded data, in file
	// order.
	HL7Languages = hl7LanguageData.all

	// hl7LanguageByCode is the data lookup Validate uses to check Code and
	// Name.
	hl7LanguageByCode = hl7LanguageData.byCode
)

// hl7LanguageRow mirrors one element of hl7-language.json, which has no id.
type hl7LanguageRow struct {
	Code string `json:"code"`
	Name string `json:"name"`
}

// hl7LanguageDataset is the embedded data in file order and by code.
type hl7LanguageDataset struct {
	all    []HL7Language
	byCode map[string]string
}

// mustLoadHL7Languages decodes the embedded rows, gives each one a new ID, and
// indexes them by code. The data is checked by the package tests, so a failure
// here is a bug in the embedded data.
func mustLoadHL7Languages() hl7LanguageDataset {
	var rows []hl7LanguageRow

	if err := json.Unmarshal(HL7LanguageJSON, &rows); err != nil {
		panic(fmt.Errorf("hl7_language: loading hl7-language.json: %w", err))
	}

	dataset := hl7LanguageDataset{
		all:    make([]HL7Language, len(rows)),
		byCode: make(map[string]string, len(rows)),
	}

	for i, row := range rows {
		dataset.all[i] = HL7Language{
			Id:   id.Random(),
			Code: row.Code,
			Name: row.Name,
		}
		dataset.byCode[row.Code] = row.Name
	}

	return dataset
}
