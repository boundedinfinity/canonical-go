package time

// Source of truth: the ## Lookup and ## Data sections of
// domain-model/measurement/time/age.md

//go:generate cp ../../../../domain-model/measurement/time/age.json .

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

var (
	//go:embed age.json
	ageJSON []byte

	// Ages holds every age in the embedded data.
	Ages = mustLoadAges()
)

// AgeList is a set of Ages with the lookups from the spec. Every name lookup
// ignores case.
type AgeList struct {
	all    []Age
	byName map[string]int
}

// All returns every age, sorted by start year, with an age that has no start
// first.
func (this AgeList) All() []Age {
	return slices.Clone(this.all)
}

// Get returns the single age whose Name equals term.
func (this AgeList) Get(term string) (Age, bool) {
	if i, ok := this.byName[strings.ToLower(term)]; ok {
		return this.all[i], true
	}

	return Age{}, false
}

// Find returns the result of Get if there is one. Otherwise it returns every
// age whose Name contains term, in data order. It may return several ages, or
// none.
func (this AgeList) Find(term string) []Age {
	if age, ok := this.Get(term); ok {
		return []Age{age}
	}

	lc := strings.ToLower(term)
	var found []Age

	for _, age := range this.all {
		if strings.Contains(strings.ToLower(age.Name), lc) {
			found = append(found, age)
		}
	}

	return found
}

// During returns every age whose Range contains y, in data order. Ages
// overlap, so it may return several ages, or none.
func (this AgeList) During(y Year) []Age {
	var found []Age

	for _, age := range this.all {
		if age.Range.Contains(y) {
			found = append(found, age)
		}
	}

	return found
}

// Resolve returns the age with the given Name, so an AgeList is a
// resolver.Resolver[string, Age]. It fails with ErrNotFound.
func (this AgeList) Resolve(name string) (Age, error) {
	if age, ok := this.Get(name); ok {
		return age, nil
	}

	return Age{}, fmt.Errorf("age %q %w", name, ErrNotFound)
}

// mustLoadAges decodes the embedded age DTOs (validating each one) and
// indexes them. The data is checked by the package tests, so a failure here
// is a bug in the embedded data.
func mustLoadAges() AgeList {
	var dtos []AgeDto

	if err := json.Unmarshal(ageJSON, &dtos); err != nil {
		panic(fmt.Errorf("time: loading age.json: %w", err))
	}

	list := AgeList{
		all:    make([]Age, len(dtos)),
		byName: map[string]int{},
	}

	for i, dto := range dtos {
		age, err := dto.ToModel()

		if err != nil {
			panic(fmt.Errorf("time: loading age.json: %w", err))
		}

		list.all[i] = age
		list.byName[strings.ToLower(age.Name)] = i
	}

	return list
}
