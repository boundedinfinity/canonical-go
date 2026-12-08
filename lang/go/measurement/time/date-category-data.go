package time

// Source of truth: the data file linked from
// canonical-entities/docs/measurement/time/date-category.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
)

// DateCategoryJSON is the embedded copy of date-category.json: the standard
// date categories, as a JSON array of DateCategoryDto.
//
//go:embed date-category.json
var DateCategoryJSON []byte

// DateCategories holds every standard date category in the embedded data, in
// file order.
var DateCategories = mustLoadDateCategories()

func mustLoadDateCategories() []DateCategory {
	var dtos []DateCategoryDto

	if err := json.Unmarshal(DateCategoryJSON, &dtos); err != nil {
		panic(fmt.Errorf("time: loading date categories: %w", err))
	}

	categories := make([]DateCategory, len(dtos))

	for i, dto := range dtos {
		category, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("time: loading date category %d: %w", i, err))
		}

		categories[i] = category
	}

	return categories
}
