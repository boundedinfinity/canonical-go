package iso_iec_5218

// Source of truth: the ## Notes section of
// canonical-entities/docs/specifications/iso/iso-iec-5218.md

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
	// ISOIEC5218JSON is the embedded copy of iso-iec-5218.json: the codes,
	// names, and descriptions.
	//go:embed iso-iec-5218.json
	ISOIEC5218JSON []byte

	// isoIEC5218Data holds the loaded data, indexed by code.
	isoIEC5218Data = mustLoadISOIEC5218s()

	// ISOIEC5218s holds every ISOIEC5218 in the embedded data, in file order.
	ISOIEC5218s = isoIEC5218Data.all

	// isoIEC5218ByCode is the data lookup Validate uses to check that Name
	// matches the file.
	isoIEC5218ByCode = isoIEC5218Data.byCode
)

// isoIEC5218Row mirrors one element of iso-iec-5218.json, which has no id.
type isoIEC5218Row struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
}

// isoIEC5218Dataset is the embedded data in file order and by code.
type isoIEC5218Dataset struct {
	all    []ISOIEC5218
	byCode map[string]ISOIEC5218
}

// mustLoadISOIEC5218s decodes the embedded rows, gives each one a new ID, and
// indexes them by code. The data is checked by the package tests, so a failure
// here is a bug in the embedded data.
func mustLoadISOIEC5218s() isoIEC5218Dataset {
	var rows []isoIEC5218Row

	if err := json.Unmarshal(ISOIEC5218JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_iec_5218: loading iso-iec-5218.json: %w", err))
	}

	dataset := isoIEC5218Dataset{
		all:    make([]ISOIEC5218, len(rows)),
		byCode: make(map[string]ISOIEC5218, len(rows)),
	}

	for i, row := range rows {
		value := ISOIEC5218{
			Id:          id.Random(),
			Code:        row.Code,
			Name:        row.Name,
			Description: optioner.OfZero(description.Description(strings.TrimSpace(row.Description))),
		}

		dataset.all[i] = value
		dataset.byCode[row.Code] = value
	}

	return dataset
}
