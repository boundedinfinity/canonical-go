package name

// Source of truth: the data file linked from
// canonical-entities/docs/person/name/name-category.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// NameCategoryJSON is the embedded copy of name-category.json: the standard
// name categories, as a JSON array of NameCategoryDto.
//
//go:embed name-category.json
var NameCategoryJSON []byte

// NameCategories holds every standard name category in the embedded data, in
// file order.
var NameCategories = mustLoadNameCategories()

func mustLoadNameCategories() []NameCategory {
	var dtos []NameCategoryDto

	if err := json.Unmarshal(NameCategoryJSON, &dtos); err != nil {
		panic(fmt.Errorf("name: loading name categories: %w", err))
	}

	categories := make([]NameCategory, len(dtos))

	for i, dto := range dtos {
		category, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("name: loading name category %d: %w", i, err))
		}

		categories[i] = category
	}

	return categories
}
