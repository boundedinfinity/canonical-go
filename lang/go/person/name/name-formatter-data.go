package name

// Source of truth: the data file linked from
// canonical-entities/docs/person/name/name-formatter.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// NameFormatterJSON is the embedded copy of name-formatter.json: the standard
// name formatters, as a JSON array of NameFormatterDto.
//
//go:embed name-formatter.json
var NameFormatterJSON []byte

// NameFormatters holds every standard name formatter in the embedded data, in
// file order.
var NameFormatters = mustLoadNameFormatters()

func mustLoadNameFormatters() []NameFormatter {
	var dtos []NameFormatterDto

	if err := json.Unmarshal(NameFormatterJSON, &dtos); err != nil {
		panic(fmt.Errorf("name: loading name formatters: %w", err))
	}

	formatters := make([]NameFormatter, len(dtos))

	for i, dto := range dtos {
		formatter, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("name: loading name formatter %d: %w", i, err))
		}

		formatters[i] = formatter
	}

	return formatters
}
