package time

// Source of truth: canonical-entities/docs/measurement/time/year-quarter-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearQuarterCollection is wrapped by every
	// YearQuarterCollection error.
	ErrInvalidYearQuarterCollection   = errorer.New("invalid year quarter collection")
	ErrYearQuarterCollectionQuarters  = errorer.New("year-quarters")
	ErrYearQuarterCollectionDuplicate = errorer.New("each year quarter must be unique")
	ErrYearQuarterCollectionOrder     = errorer.New("start must not be after end")

	errInvalidYearQuarterCollectionFn   = errorer.Func(ErrInvalidYearQuarterCollection)
	errYearQuarterCollectionIdFn        = errorer.Func(ErrInvalidYearQuarterCollection, id.ErrInvalid)
	errYearQuarterCollectionQuartersFn  = errorer.Func(ErrInvalidYearQuarterCollection, ErrYearQuarterCollectionQuarters)
	errYearQuarterCollectionDuplicateFn = errorer.Func(ErrInvalidYearQuarterCollection, ErrYearQuarterCollectionQuarters, ErrYearQuarterCollectionDuplicate)
	errYearQuarterCollectionOrderFn     = errorer.Func(ErrInvalidYearQuarterCollection, ErrYearQuarterCollectionQuarters, ErrYearQuarterCollectionOrder)
)

// YearQuarterCollection is a set of YearQuarters kept in order, earliest
// first, with each year quarter at most once.
type YearQuarterCollection struct {
	Id           id.ID         `json:"id"`
	YearQuarters []YearQuarter `json:"year-quarters"`
}

// Validate checks every field and returns all failures joined together.
func (this YearQuarterCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errYearQuarterCollectionIdFn("%w", err))
	}

	seen := map[string]int{}

	for i, yearQuarter := range this.YearQuarters {
		if err := yearQuarter.Validate(); err != nil {
			errs = append(errs, errYearQuarterCollectionQuartersFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[yearQuarter.String()]; ok {
			errs = append(errs, errYearQuarterCollectionDuplicateFn("%s repeats [%d]", yearQuarter, j))
		} else {
			seen[yearQuarter.String()] = i
		}
	}

	return errorer.Join(errs...)
}

// AddYearQuarter adds the year quarter to YearQuarters, keeping order.
func (this *YearQuarterCollection) AddYearQuarter(yq YearQuarter) error {
	if err := yq.Validate(); err != nil {
		return err
	}

	if slices.ContainsFunc(this.YearQuarters, func(other YearQuarter) bool { return other.Compare(yq) == 0 }) {
		return nil
	}

	this.YearQuarters = append(this.YearQuarters, yq)
	slices.SortFunc(this.YearQuarters, func(a, b YearQuarter) int { return a.Compare(b) })

	return nil
}

// AddRange adds every year quarter from start to end, both included, crossing
// year boundaries. It fails, adding nothing, when start comes after end.
func (this *YearQuarterCollection) AddRange(start, end YearQuarter) error {
	if err := start.Validate(); err != nil {
		return errYearQuarterCollectionQuartersFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errYearQuarterCollectionQuartersFn("%w", err)
	}

	if start.Compare(end) > 0 {
		return errYearQuarterCollectionOrderFn("%s is after %s", start, end)
	}

	for current := start; ; current = current.next() {
		if err := this.AddYearQuarter(current); err != nil {
			return err
		}

		if current.Compare(end) == 0 {
			return nil
		}
	}
}

// Before reports whether the year quarter comes before every year quarter in
// YearQuarters.
func (this YearQuarterCollection) Before(yq YearQuarter) bool {
	if len(this.YearQuarters) == 0 || yq.Validate() != nil {
		return false
	}

	return yq.Compare(this.YearQuarters[0]) < 0
}

// After reports whether the year quarter comes after every year quarter in
// YearQuarters.
func (this YearQuarterCollection) After(yq YearQuarter) bool {
	if len(this.YearQuarters) == 0 || yq.Validate() != nil {
		return false
	}

	return yq.Compare(this.YearQuarters[len(this.YearQuarters)-1]) > 0
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterCollection) MarshalJSON() ([]byte, error) {
	type alias YearQuarterCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *YearQuarterCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearQuarterCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidYearQuarterCollectionFn("%w", err)
	}

	collection := YearQuarterCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewYearQuarterCollection returns a validated collection with a new ID, in
// order.
func NewYearQuarterCollection(yearQuarters []YearQuarter) (YearQuarterCollection, error) {
	collection := YearQuarterCollection{Id: id.Random(), YearQuarters: slices.Clone(yearQuarters)}
	slices.SortFunc(collection.YearQuarters, func(a, b YearQuarter) int { return a.Compare(b) })

	if err := collection.Validate(); err != nil {
		return YearQuarterCollection{}, err
	}

	return collection, nil
}

// MustNewYearQuarterCollection is like NewYearQuarterCollection but panics if
// it is invalid.
func MustNewYearQuarterCollection(yearQuarters []YearQuarter) YearQuarterCollection {
	collection, err := NewYearQuarterCollection(yearQuarters)

	if err != nil {
		panic(err)
	}

	return collection
}
