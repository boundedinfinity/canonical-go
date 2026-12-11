package iso_8559_1

// Source of truth: canonical-entities/docs/specifications/iso/iso-8559-1.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISO85591JSON is the embedded copy of iso-8559-1.json.
//
//go:embed iso-8559-1.json
var ISO85591JSON []byte

// ISO85591s holds every body measurement in the embedded data, in file order.
var ISO85591s = loadISO85591s()

// iso85591Names is the set of the file's names, which Validate checks.
var iso85591Names = loadISO85591Names()

// iso85591ByName is the data lookup behind Validate.
var iso85591ByName = func() map[string]ISO85591 {
	byName := make(map[string]ISO85591, len(ISO85591s))

	for _, measurement := range ISO85591s {
		byName[measurement.Name] = measurement
	}

	return byName
}()

// iso85591Row mirrors one element of iso-8559-1.json. It is decoded without
// the DTO so loading doesn't depend on Validate (which reads the loaded data).
type iso85591Row struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

func loadISO85591s() []ISO85591 {
	var rows []iso85591Row

	if err := json.Unmarshal(ISO85591JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_8559_1: loading iso-8559-1.json: %w", err))
	}

	measurements := make([]ISO85591, len(rows))

	for i, row := range rows {
		measurements[i] = ISO85591{Id: row.Id, Name: row.Name, Description: row.Description}
	}

	return measurements
}

func loadISO85591Names() map[string]bool {
	var rows []struct {
		Name string `json:"name"`
	}

	if err := json.Unmarshal(ISO85591JSON, &rows); err != nil {
		panic(fmt.Errorf("iso_8559_1: loading iso-8559-1.json: %w", err))
	}

	names := make(map[string]bool, len(rows))

	for _, row := range rows {
		names[row.Name] = true
	}

	return names
}
