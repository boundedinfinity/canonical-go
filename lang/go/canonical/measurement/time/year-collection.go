package time

// Source of truth: canonical-entities/docs/measurement/time/year-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearCollection is wrapped by every YearCollection error.
	ErrInvalidYearCollection   = errorer.New("invalid year collection")
	ErrYearCollectionYears     = errorer.New("years")
	ErrYearCollectionDuplicate = errorer.New("each year must be unique")
	ErrYearCollectionOrder     = errorer.New("start must not be after end")

	errInvalidYearCollectionFn   = errorer.Func(ErrInvalidYearCollection)
	errYearCollectionIdFn        = errorer.Func(ErrInvalidYearCollection, id.ErrInvalid)
	errYearCollectionYearsFn     = errorer.Func(ErrInvalidYearCollection, ErrYearCollectionYears)
	errYearCollectionDuplicateFn = errorer.Func(ErrInvalidYearCollection, ErrYearCollectionYears, ErrYearCollectionDuplicate)
	errYearCollectionOrderFn     = errorer.Func(ErrInvalidYearCollection, ErrYearCollectionYears, ErrYearCollectionOrder)
)

// YearCollection is a set of Years kept in ascending order with each year at
// most once.
type YearCollection struct {
	Id    id.ID  `json:"id"`
	Years []Year `json:"years"`
}

// Validate checks every field and returns all failures joined together.
func (this YearCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errYearCollectionIdFn("%w", err))
	}

	seen := map[int]int{}

	for i, year := range this.Years {
		if err := year.Validate(); err != nil {
			errs = append(errs, errYearCollectionYearsFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[year.Year]; ok {
			errs = append(errs, errYearCollectionDuplicateFn("%s repeats [%d]", year, j))
		} else {
			seen[year.Year] = i
		}
	}

	return errorer.Join(errs...)
}

// AddYear adds the year to Years, keeping ascending order. Adding a year that
// is already present does nothing.
func (this *YearCollection) AddYear(y Year) error {
	if err := y.Validate(); err != nil {
		return err
	}

	if this.has(y.Year) {
		return nil
	}

	this.Years = append(this.Years, y)
	slices.SortFunc(this.Years, func(a, b Year) int { return a.Compare(b) })

	return nil
}

// AddRange adds every year from start to end, both included. Years do not
// repeat, so a first after the second adds nothing and fails.
func (this *YearCollection) AddRange(start, end Year) error {
	if err := start.Validate(); err != nil {
		return errYearCollectionYearsFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errYearCollectionYearsFn("%w", err)
	}

	if start.Compare(end) > 0 {
		return errYearCollectionOrderFn("%s is after %s", start, end)
	}

	for number := start.Year; number <= end.Year; number++ {
		if err := this.AddYear(Year{Year: number}); err != nil {
			return err
		}
	}

	return nil
}

// Before reports whether the year comes before every year in Years.
func (this YearCollection) Before(y Year) bool {
	if len(this.Years) == 0 || y.Validate() != nil {
		return false
	}

	return y.Compare(this.Years[0]) < 0
}

// After reports whether the year comes after every year in Years.
func (this YearCollection) After(y Year) bool {
	if len(this.Years) == 0 || y.Validate() != nil {
		return false
	}

	return y.Compare(this.Years[len(this.Years)-1]) > 0
}

func (this YearCollection) has(number int) bool {
	return slices.ContainsFunc(this.Years, func(y Year) bool { return y.Year == number })
}

// MarshalJSON implements json.Marshaler.
func (this YearCollection) MarshalJSON() ([]byte, error) {
	type alias YearCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *YearCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidYearCollectionFn("%w", err)
	}

	collection := YearCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewYearCollection returns a validated collection with a new ID, with the
// years put in ascending order.
func NewYearCollection(years []Year) (YearCollection, error) {
	collection := YearCollection{Id: id.Random(), Years: slices.Clone(years)}
	slices.SortFunc(collection.Years, func(a, b Year) int { return a.Compare(b) })

	if err := collection.Validate(); err != nil {
		return YearCollection{}, err
	}

	return collection, nil
}

// MustNewYearCollection is like NewYearCollection but panics if it is invalid.
func MustNewYearCollection(years []Year) YearCollection {
	collection, err := NewYearCollection(years)

	if err != nil {
		panic(err)
	}

	return collection
}
