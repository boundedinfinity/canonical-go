package cellular

// Source of truth: canonical-entities/docs/phone/cellular/duplex-mode.md

import (
	"encoding/json"
	"fmt"

	_ "embed"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// DuplexModeJSON is the embedded copy of duplex-mode.json.
//
//go:embed duplex-mode.json
var DuplexModeJSON []byte

// DuplexModes holds every duplex mode in the embedded data, in file order.
var DuplexModes = loadDuplexModes()

var (
	duplexModeByAbbreviation = indexByAbbreviation(DuplexModes)
	duplexModeName           = indexNames(DuplexModes)
)

type duplexModeRow struct {
	Id           string `json:"id"`
	Abbreviation string `json:"abbreviation"`
	Name         string `json:"name"`
}

func loadDuplexModes() []DuplexMode {
	var rows []duplexModeRow

	if err := json.Unmarshal(DuplexModeJSON, &rows); err != nil {
		panic(fmt.Errorf("cellular: loading duplex-mode.json: %w", err))
	}

	modes := make([]DuplexMode, len(rows))

	for i, row := range rows {
		modes[i] = DuplexMode{
			Id:           mustParseId(row.Id),
			Abbreviation: row.Abbreviation,
			Name:         row.Name,
		}
	}

	return modes
}

func mustParseId(s string) id.ID {
	parsed, err := id.Parse(s)

	if err != nil {
		panic(err)
	}

	return parsed
}

func indexByAbbreviation(modes []DuplexMode) map[string]DuplexMode {
	index := make(map[string]DuplexMode, len(modes))

	for _, mode := range modes {
		index[mode.Abbreviation] = mode
	}

	return index
}

func indexNames(modes []DuplexMode) map[string]string {
	index := make(map[string]string, len(modes))

	for _, mode := range modes {
		index[mode.Abbreviation] = mode.Name
	}

	return index
}
