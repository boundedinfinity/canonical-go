package hl7_administrative_gender

// Source of truth: the ## Notes section of
// canonical-entities/docs/specifications/hl7/hl7-administrative-gender.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// HL7AdministrativeGenderJSON is the embedded copy of
	// hl7-administrative-gender.json: the codes, names, and descriptions.
	//go:embed hl7-administrative-gender.json
	HL7AdministrativeGenderJSON []byte

	// hl7AdministrativeGenderData holds the loaded data, indexed by code.
	hl7AdministrativeGenderData = mustLoadHL7AdministrativeGenders()

	// HL7AdministrativeGenders holds every HL7AdministrativeGender in the
	// embedded data, in file order.
	HL7AdministrativeGenders = hl7AdministrativeGenderData.all

	// hl7AdministrativeGenderByCode is the data lookup Validate uses to check
	// that Name matches the file.
	hl7AdministrativeGenderByCode = hl7AdministrativeGenderData.byCode
)

// hl7AdministrativeGenderRow mirrors one element of
// hl7-administrative-gender.json, which has no id.
type hl7AdministrativeGenderRow struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// hl7AdministrativeGenderDataset is the embedded data in file order and by
// code.
type hl7AdministrativeGenderDataset struct {
	all    []HL7AdministrativeGender
	byCode map[string]HL7AdministrativeGender
}

// mustLoadHL7AdministrativeGenders decodes the embedded rows, gives each one a
// new ID, and indexes them by code. The data is checked by the package tests,
// so a failure here is a bug in the embedded data.
func mustLoadHL7AdministrativeGenders() hl7AdministrativeGenderDataset {
	var rows []hl7AdministrativeGenderRow

	if err := json.Unmarshal(HL7AdministrativeGenderJSON, &rows); err != nil {
		panic(fmt.Errorf("hl7_administrative_gender: loading hl7-administrative-gender.json: %w", err))
	}

	dataset := hl7AdministrativeGenderDataset{
		all:    make([]HL7AdministrativeGender, len(rows)),
		byCode: make(map[string]HL7AdministrativeGender, len(rows)),
	}

	for i, row := range rows {
		gender := HL7AdministrativeGender{
			Id:          id.Random(),
			Code:        row.Code,
			Name:        row.Name,
			Description: optioner.OfZero(description.Description(strings.TrimSpace(row.Description))),
		}

		dataset.all[i] = gender
		dataset.byCode[row.Code] = gender
	}

	return dataset
}
