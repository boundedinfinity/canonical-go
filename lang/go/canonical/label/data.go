package label

// Source of truth: docs/global-notes/sql.md (Data sets)

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// LabelJSON is the embedded copy of the starter label data set.
//
//go:embed label.json
var LabelJSON []byte

// LabelsData holds the labels in the embedded data set, in file order. The
// JSON is read without validation so package initialization cannot depend on
// this package's validators; the repository validates each label when it
// writes it.
var LabelsData = loadLabelsData()

type labelRow struct {
	Id          string    `json:"id"`
	Name        string    `json:"name"`
	Acronyms    *[]string `json:"acronyms"`
	Description *string   `json:"description"`
}

func loadLabelsData() []Label {
	var rows []labelRow

	if err := json.Unmarshal(LabelJSON, &rows); err != nil {
		panic(fmt.Errorf("label: loading label.json: %w", err))
	}

	labels := make([]Label, len(rows))

	for i, row := range rows {
		key, err := id.Parse(row.Id)

		if err != nil {
			panic(fmt.Errorf("label: label.json: %w", err))
		}

		value := Label{Id: key, Name: row.Name}

		if row.Acronyms != nil {
			value.Acronyms = optioner.Some(*row.Acronyms)
		}

		if row.Description != nil {
			value.Description = optioner.Some(description.Description(*row.Description))
		}

		labels[i] = value
	}

	return labels
}
