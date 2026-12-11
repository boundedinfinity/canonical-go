package person

// Source of truth: the data file linked from
// canonical-entities/docs/person/sex.md

import (
	_ "embed"
	"encoding/json"
	"fmt"

	hl7_administrative_gender "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/hl7/hl7-administrative-gender"
	iso_iec_5218 "github.com/boundedinfinity/canonical-go/lang/go/canonical/specification/iso/iso-iec-5218"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// SexJSON is the embedded copy of sex.json: the usual sexes, with their names,
// descriptions and codes in each standard.
//
//go:embed sex.json
var SexJSON []byte

// Sexes holds every usual sex in the embedded data, in file order.
var Sexes = mustLoadSexes()

// sexRow mirrors one element of sex.json, which has no id.
type sexRow struct {
	Name                    string `json:"name"`
	Description             string `json:"description"`
	HL7AdministrativeGender string `json:"hl7-administrative-gender"`
	ISOIEC5218              string `json:"iso-iec-5218"`
}

func mustLoadSexes() []Sex {
	var rows []sexRow

	if err := json.Unmarshal(SexJSON, &rows); err != nil {
		panic(fmt.Errorf("person: loading sex.json: %w", err))
	}

	sexes := make([]Sex, len(rows))

	for i, row := range rows {
		var iso optioner.Option[iso_iec_5218.ISOIEC5218]

		if row.ISOIEC5218 != "" {
			iso = optioner.Some(findISOIEC5218(row.ISOIEC5218))
		}

		var gender optioner.Option[hl7_administrative_gender.HL7AdministrativeGender]

		if row.HL7AdministrativeGender != "" {
			gender = optioner.Some(findHL7AdministrativeGender(row.HL7AdministrativeGender))
		}

		sex, err := NewSex(optioner.OfZero(row.Name), optioner.OfZero(description.Description(row.Description)), iso, gender)

		if err != nil {
			panic(fmt.Errorf("person: loading sex %q: %w", row.Name, err))
		}

		sexes[i] = sex
	}

	return sexes
}

func findISOIEC5218(code string) iso_iec_5218.ISOIEC5218 {
	for _, entry := range iso_iec_5218.ISOIEC5218s {
		if entry.Code == code {
			return entry
		}
	}

	panic(fmt.Errorf("person: sex.json refers to ISO/IEC 5218 code %q, which is not in the data", code))
}

func findHL7AdministrativeGender(code string) hl7_administrative_gender.HL7AdministrativeGender {
	for _, entry := range hl7_administrative_gender.HL7AdministrativeGenders {
		if entry.Code == code {
			return entry
		}
	}

	panic(fmt.Errorf("person: sex.json refers to HL7 Administrative Gender code %q, which is not in the data", code))
}
