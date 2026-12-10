package time

// Source of truth: the age.json data file linked from
// canonical-entities/docs/measurement/time/historical-age.md

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// HistoricalAgeJSON is the embedded copy of age.json: the historical ages,
// each with a name and a year range.
//
//go:embed age.json
var HistoricalAgeJSON []byte

// HistoricalAges holds every historical age in the embedded data, in file
// order (by start year, with the age that has no start first).
var HistoricalAges = mustLoadHistoricalAges()

// historicalAgeData is the data file's shape: the range is written as an
// object with optional start and end years.
type historicalAgeData struct {
	Name  string `json:"name"`
	Range struct {
		Start *int `json:"start"`
		End   *int `json:"end"`
	} `json:"range"`
}

func mustLoadHistoricalAges() []HistoricalAge {
	var rows []historicalAgeData

	if err := json.Unmarshal(HistoricalAgeJSON, &rows); err != nil {
		panic(fmt.Errorf("time: loading historical ages: %w", err))
	}

	ages := make([]HistoricalAge, len(rows))
	seen := make(map[string]int, len(rows))

	for i, row := range rows {
		yearRange := YearRange{}

		if row.Range.Start != nil {
			yearRange.Start = optioner.Some(Year{Year: *row.Range.Start})
		}

		if row.Range.End != nil {
			yearRange.End = optioner.Some(Year{Year: *row.Range.End})
		}

		age := HistoricalAge{Id: id.Random(), Name: row.Name, Range: yearRange}

		if err := age.Validate(); err != nil {
			panic(fmt.Errorf("time: historical age %d: %w", i, err))
		}

		key := strings.ToLower(age.Name)

		if j, ok := seen[key]; ok {
			panic(fmt.Errorf("time: historical age %d repeats name %q from %d", i, age.Name, j))
		}

		seen[key] = i
		ages[i] = age
	}

	return ages
}

// GetHistoricalAge returns the age whose name equals the term, ignoring case.
// It fails if no age has that name.
func GetHistoricalAge(term string) (HistoricalAge, error) {
	for _, age := range HistoricalAges {
		if strings.EqualFold(age.Name, term) {
			return age, nil
		}
	}

	return HistoricalAge{}, errHistoricalAgeNotFoundFn("%q", term)
}

// FindHistoricalAges returns the age whose name equals the term exactly, or
// else every age whose name contains the term, ignoring case.
func FindHistoricalAges(term string) []HistoricalAge {
	for _, age := range HistoricalAges {
		if strings.EqualFold(age.Name, term) {
			return []HistoricalAge{age}
		}
	}

	var matches []HistoricalAge
	term = strings.ToLower(term)

	for _, age := range HistoricalAges {
		if strings.Contains(strings.ToLower(age.Name), term) {
			matches = append(matches, age)
		}
	}

	return matches
}

// HistoricalAgesDuring returns every age whose range contains the year, both
// ends included. Ages overlap, so it may return several ages or none.
func HistoricalAgesDuring(y Year) []HistoricalAge {
	var ages []HistoricalAge

	for _, age := range HistoricalAges {
		if age.Range.Contains(y) {
			ages = append(ages, age)
		}
	}

	return ages
}
