package time

// Source of truth: canonical-entities/docs/measurement/time/month-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidMonthCollection is wrapped by every MonthCollection error.
	ErrInvalidMonthCollection   = errorer.New("invalid month collection")
	ErrMonthCollectionMonths    = errorer.New("months")
	ErrMonthCollectionDuplicate = errorer.New("each month must be unique")

	errInvalidMonthCollectionFn   = errorer.Func(ErrInvalidMonthCollection)
	errMonthCollectionIdFn        = errorer.Func(ErrInvalidMonthCollection, id.ErrInvalid)
	errMonthCollectionMonthsFn    = errorer.Func(ErrInvalidMonthCollection, ErrMonthCollectionMonths)
	errMonthCollectionDuplicateFn = errorer.Func(ErrInvalidMonthCollection, ErrMonthCollectionMonths, ErrMonthCollectionDuplicate)
)

// MonthCollection is a set of Months kept in calendar order, January first,
// with each month at most once.
type MonthCollection struct {
	Id     id.ID   `json:"id"`
	Months []Month `json:"months"`
}

// Validate checks every field and returns all failures joined together.
func (this MonthCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errMonthCollectionIdFn("%w", err))
	}

	seen := map[int]int{}

	for i, month := range this.Months {
		if err := month.Validate(); err != nil {
			errs = append(errs, errMonthCollectionMonthsFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[month.Number()]; ok {
			errs = append(errs, errMonthCollectionDuplicateFn("%q repeats [%d]", month, j))
		} else {
			seen[month.Number()] = i
		}
	}

	return errorer.Join(errs...)
}

// AddMonth adds the month to Months, keeping calendar order. Adding a month
// that is already present does nothing.
func (this *MonthCollection) AddMonth(m Month) error {
	if err := m.Validate(); err != nil {
		return err
	}

	if this.has(m.Number()) {
		return nil
	}

	this.Months = append(this.Months, m)
	slices.SortFunc(this.Months, func(a, b Month) int { return a.Number() - b.Number() })

	return nil
}

// AddRange adds every month from start to end, both included. When start comes
// after end the range wraps past December.
func (this *MonthCollection) AddRange(start, end Month) error {
	if err := start.Validate(); err != nil {
		return errMonthCollectionMonthsFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errMonthCollectionMonthsFn("%w", err)
	}

	number := start.Number()

	for {
		if err := this.AddMonth(MonthsOfYear[number-1]); err != nil {
			return err
		}

		if number == end.Number() {
			return nil
		}

		number = number%12 + 1
	}
}

// Contains reports whether the month is in Months.
func (this MonthCollection) Contains(m Month) bool {
	if m.Validate() != nil {
		return false
	}

	return this.has(m.Number())
}

// Before reports whether the month comes before every month in Months. It is
// always false when Months is empty or the month is invalid.
func (this MonthCollection) Before(m Month) bool {
	if len(this.Months) == 0 || m.Validate() != nil {
		return false
	}

	return m.Number() < this.Months[0].Number()
}

// After reports whether the month comes after every month in Months. It is
// always false when Months is empty or the month is invalid.
func (this MonthCollection) After(m Month) bool {
	if len(this.Months) == 0 || m.Validate() != nil {
		return false
	}

	return m.Number() > this.Months[len(this.Months)-1].Number()
}

func (this MonthCollection) has(number int) bool {
	return slices.ContainsFunc(this.Months, func(m Month) bool { return m.Number() == number })
}

// MarshalJSON implements json.Marshaler.
func (this MonthCollection) MarshalJSON() ([]byte, error) {
	type alias MonthCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *MonthCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias MonthCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidMonthCollectionFn("%w", err)
	}

	collection := MonthCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewMonthCollection returns a validated collection with a new ID, with the
// months put in calendar order.
func NewMonthCollection(months []Month) (MonthCollection, error) {
	collection := MonthCollection{Id: id.Random(), Months: slices.Clone(months)}
	slices.SortFunc(collection.Months, func(a, b Month) int { return a.Number() - b.Number() })

	if err := collection.Validate(); err != nil {
		return MonthCollection{}, err
	}

	return collection, nil
}

// MustNewMonthCollection is like NewMonthCollection but panics if it is
// invalid.
func MustNewMonthCollection(months []Month) MonthCollection {
	collection, err := NewMonthCollection(months)

	if err != nil {
		panic(err)
	}

	return collection
}
