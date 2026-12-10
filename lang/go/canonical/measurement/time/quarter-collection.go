package time

// Source of truth: canonical-entities/docs/measurement/time/quarter-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidQuarterCollection is wrapped by every QuarterCollection error.
	ErrInvalidQuarterCollection   = errorer.New("invalid quarter collection")
	ErrQuarterCollectionQuarters  = errorer.New("quarters")
	ErrQuarterCollectionDuplicate = errorer.New("each quarter must be unique")

	errInvalidQuarterCollectionFn   = errorer.Func(ErrInvalidQuarterCollection)
	errQuarterCollectionIdFn        = errorer.Func(ErrInvalidQuarterCollection, id.ErrInvalid)
	errQuarterCollectionQuartersFn  = errorer.Func(ErrInvalidQuarterCollection, ErrQuarterCollectionQuarters)
	errQuarterCollectionDuplicateFn = errorer.Func(ErrInvalidQuarterCollection, ErrQuarterCollectionQuarters, ErrQuarterCollectionDuplicate)
)

// QuarterCollection is a set of Quarters kept in ascending order from Q1 with
// each quarter at most once.
type QuarterCollection struct {
	Id       id.ID     `json:"id"`
	Quarters []Quarter `json:"quarters"`
}

// Validate checks every field and returns all failures joined together.
func (this QuarterCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errQuarterCollectionIdFn("%w", err))
	}

	seen := map[int]int{}

	for i, quarter := range this.Quarters {
		if err := quarter.Validate(); err != nil {
			errs = append(errs, errQuarterCollectionQuartersFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[quarter.Number]; ok {
			errs = append(errs, errQuarterCollectionDuplicateFn("%q repeats [%d]", quarter, j))
		} else {
			seen[quarter.Number] = i
		}
	}

	return errorer.Join(errs...)
}

// AddQuarter adds the quarter to Quarters, keeping ascending order. Adding a
// quarter that is already present does nothing.
func (this *QuarterCollection) AddQuarter(q Quarter) error {
	if err := q.Validate(); err != nil {
		return err
	}

	if this.has(q.Number) {
		return nil
	}

	this.Quarters = append(this.Quarters, q)
	slices.SortFunc(this.Quarters, func(a, b Quarter) int { return a.Number - b.Number })

	return nil
}

// AddRange adds every quarter from start to end, both included. Because a
// QuarterRange does not wrap, nothing is added when start comes after end.
func (this *QuarterCollection) AddRange(start, end Quarter) error {
	if err := start.Validate(); err != nil {
		return errQuarterCollectionQuartersFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errQuarterCollectionQuartersFn("%w", err)
	}

	if start.Number > end.Number {
		return nil
	}

	for number := start.Number; number <= end.Number; number++ {
		if err := this.AddQuarter(Quarter{Number: number}); err != nil {
			return err
		}
	}

	return nil
}

// Before reports whether the quarter comes before every quarter in Quarters.
func (this QuarterCollection) Before(q Quarter) bool {
	if len(this.Quarters) == 0 || q.Validate() != nil {
		return false
	}

	return q.Number < this.Quarters[0].Number
}

// After reports whether the quarter comes after every quarter in Quarters.
func (this QuarterCollection) After(q Quarter) bool {
	if len(this.Quarters) == 0 || q.Validate() != nil {
		return false
	}

	return q.Number > this.Quarters[len(this.Quarters)-1].Number
}

func (this QuarterCollection) has(number int) bool {
	return slices.ContainsFunc(this.Quarters, func(q Quarter) bool { return q.Number == number })
}

// MarshalJSON implements json.Marshaler.
func (this QuarterCollection) MarshalJSON() ([]byte, error) {
	type alias QuarterCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *QuarterCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias QuarterCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidQuarterCollectionFn("%w", err)
	}

	collection := QuarterCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewQuarterCollection returns a validated collection with a new ID, with the
// quarters put in ascending order.
func NewQuarterCollection(quarters []Quarter) (QuarterCollection, error) {
	collection := QuarterCollection{Id: id.Random(), Quarters: slices.Clone(quarters)}
	slices.SortFunc(collection.Quarters, func(a, b Quarter) int { return a.Number - b.Number })

	if err := collection.Validate(); err != nil {
		return QuarterCollection{}, err
	}

	return collection, nil
}

// MustNewQuarterCollection is like NewQuarterCollection but panics if it is
// invalid.
func MustNewQuarterCollection(quarters []Quarter) QuarterCollection {
	collection, err := NewQuarterCollection(quarters)

	if err != nil {
		panic(err)
	}

	return collection
}
