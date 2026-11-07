package time

// Source of truth: domain-model/measurement/time/quarter-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidQuarterCollection is wrapped by every QuarterCollection
	// validation error.
	ErrInvalidQuarterCollection = errorer.New("invalid quarter collection")
	ErrQuarters                 = errorer.New("quarters")
	ErrDuplicateQuarter         = errorer.New("duplicate quarter")

	errQuarterCollectionQuartersFn  = errorer.Func(ErrInvalidQuarterCollection, ErrQuarters)
	errQuarterCollectionDuplicateFn = errorer.Func(ErrInvalidQuarterCollection, ErrQuarters, ErrDuplicateQuarter)
	errQuarterCollectionIdFn        = errorer.Func(ErrInvalidQuarterCollection, id.ErrInvalid)
)

// QuarterCollection is a set of quarters of the year, e.g. the quarters a
// report is published in. Quarters are kept in order (Q1 first), each at most
// once.
type QuarterCollection struct {
	Id       id.ID     `json:"id"`
	Quarters []Quarter `json:"quarters"`
}

// AddQuarter adds q to Quarters, keeping order. Adding a quarter that is
// already present does nothing. It returns an error wrapping
// ErrInvalidQuarter if q is invalid.
func (this *QuarterCollection) AddQuarter(q Quarter) error {
	if err := q.Validate(); err != nil {
		return err
	}

	if slices.Contains(this.Quarters, q) {
		return nil
	}

	i := slices.IndexFunc(this.Quarters, func(other Quarter) bool { return other > q })

	if i < 0 {
		i = len(this.Quarters)
	}

	this.Quarters = slices.Insert(this.Quarters, i, q)
	return nil
}

// AddRange adds every quarter from start to end, inclusive. If start comes
// after end, the range wraps past Q4: Q4 to Q1 adds Q4 and Q1. It returns an
// error wrapping ErrInvalidQuarter, and adds nothing, if either quarter is
// invalid.
func (this *QuarterCollection) AddRange(start, end Quarter) error {
	if err := start.Validate(); err != nil {
		return err
	}

	if err := end.Validate(); err != nil {
		return err
	}

	for q := start; ; q = q%4 + 1 {
		this.AddQuarter(q)

		if q == end {
			return nil
		}
	}
}

// Before reports whether q comes before every quarter in Quarters, i.e.
// before the earliest one. It is false when Quarters is empty or q is
// invalid.
func (this QuarterCollection) Before(q Quarter) bool {
	return q.Validate() == nil && len(this.Quarters) > 0 && q < slices.Min(this.Quarters)
}

// After reports whether q comes after every quarter in Quarters, i.e. after the
// latest one. It is false when Quarters is empty or q is invalid.
func (this QuarterCollection) After(q Quarter) bool {
	return q.Validate() == nil && len(this.Quarters) > 0 && q > slices.Max(this.Quarters)
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidQuarterCollection and ErrQuarters. An invalid
// quarter also wraps ErrInvalidQuarter, and a repeated quarter
// ErrDuplicateQuarter.
func (this QuarterCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errQuarterCollectionIdFn("%w", err))
	}
	var seen [5]bool

	for _, q := range this.Quarters {
		if err := q.Validate(); err != nil {
			errs = append(errs, errQuarterCollectionQuartersFn("%w", err))
			continue
		}

		if seen[q] {
			errs = append(errs, errQuarterCollectionDuplicateFn("%s", q))
		}

		seen[q] = true
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler. An empty QuarterCollection encodes
// its Quarters as [] rather than null.
func (this QuarterCollection) MarshalJSON() ([]byte, error) {
	type alias QuarterCollection

	if this.Quarters == nil {
		this.Quarters = []Quarter{}
	}

	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// QuarterCollection. A JSON null leaves the QuarterCollection unchanged.
func (this *QuarterCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias QuarterCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	c := QuarterCollection(decoded)

	if err := c.Validate(); err != nil {
		return err
	}

	*this = c
	return nil
}

// NewQuarterCollection returns a QuarterCollection holding quarters, in order
// with repeats removed. It returns an error wrapping ErrInvalidQuarter if any
// quarter is invalid.
func NewQuarterCollection(quarters ...Quarter) (QuarterCollection, error) {
	c := QuarterCollection{Id: id.New()}

	for _, q := range quarters {
		if err := c.AddQuarter(q); err != nil {
			return QuarterCollection{}, err
		}
	}

	return c, nil
}

// MustNewQuarterCollection is like NewQuarterCollection but panics if any
// quarter is invalid.
func MustNewQuarterCollection(quarters ...Quarter) QuarterCollection {
	c, err := NewQuarterCollection(quarters...)

	if err != nil {
		panic(err)
	}

	return c
}
