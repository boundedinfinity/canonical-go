package time

// Source of truth: canonical-entities/docs/measurement/time/day-of-week-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidDayOfWeekCollection is wrapped by every DayOfWeekCollection
	// error.
	ErrInvalidDayOfWeekCollection   = errorer.New("invalid day of week collection")
	ErrDayOfWeekCollectionDays      = errorer.New("days")
	ErrDayOfWeekCollectionDuplicate = errorer.New("each day must be unique")

	errInvalidDayOfWeekCollectionFn   = errorer.Func(ErrInvalidDayOfWeekCollection)
	errDayOfWeekCollectionIdFn        = errorer.Func(ErrInvalidDayOfWeekCollection, id.ErrInvalid)
	errDayOfWeekCollectionDaysFn      = errorer.Func(ErrInvalidDayOfWeekCollection, ErrDayOfWeekCollectionDays)
	errDayOfWeekCollectionDuplicateFn = errorer.Func(ErrInvalidDayOfWeekCollection, ErrDayOfWeekCollectionDays, ErrDayOfWeekCollectionDuplicate)
)

// DayOfWeekCollection is a set of Days of Week kept in ISO 8601 order with
// each day at most once.
type DayOfWeekCollection struct {
	Id   id.ID       `json:"id"`
	Days []DayOfWeek `json:"days"`
}

// Validate checks every field and returns all failures joined together.
func (this DayOfWeekCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errDayOfWeekCollectionIdFn("%w", err))
	}

	seen := map[int]int{}

	for i, day := range this.Days {
		if err := day.Validate(); err != nil {
			errs = append(errs, errDayOfWeekCollectionDaysFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[day.Number()]; ok {
			errs = append(errs, errDayOfWeekCollectionDuplicateFn("%q repeats [%d]", day, j))
		} else {
			seen[day.Number()] = i
		}
	}

	return errorer.Join(errs...)
}

// AddDay adds the day to Days, keeping ISO 8601 order. Adding a day that is
// already present does nothing.
func (this *DayOfWeekCollection) AddDay(d DayOfWeek) error {
	if err := d.Validate(); err != nil {
		return err
	}

	if this.has(d.Number()) {
		return nil
	}

	this.Days = append(this.Days, d)
	slices.SortFunc(this.Days, func(a, b DayOfWeek) int { return a.Number() - b.Number() })

	return nil
}

// AddRange adds every day from start to end, both included. When start comes
// after end the range wraps past Sunday. It adds nothing if either day is
// invalid.
func (this *DayOfWeekCollection) AddRange(start, end DayOfWeek) error {
	if err := start.Validate(); err != nil {
		return errDayOfWeekCollectionDaysFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errDayOfWeekCollectionDaysFn("%w", err)
	}

	number := start.Number()

	for {
		if err := this.AddDay(DaysOfWeek[number-1]); err != nil {
			return err
		}

		if number == end.Number() {
			return nil
		}

		number = number%7 + 1
	}
}

// Before reports whether the day comes before every day in Days. It is always
// false when Days is empty or the day is invalid.
func (this DayOfWeekCollection) Before(d DayOfWeek) bool {
	if len(this.Days) == 0 || d.Validate() != nil {
		return false
	}

	return d.Number() < this.Days[0].Number()
}

// After reports whether the day comes after every day in Days. It is always
// false when Days is empty or the day is invalid.
func (this DayOfWeekCollection) After(d DayOfWeek) bool {
	if len(this.Days) == 0 || d.Validate() != nil {
		return false
	}

	return d.Number() > this.Days[len(this.Days)-1].Number()
}

func (this DayOfWeekCollection) has(number int) bool {
	return slices.ContainsFunc(this.Days, func(d DayOfWeek) bool { return d.Number() == number })
}

// MarshalJSON implements json.Marshaler.
func (this DayOfWeekCollection) MarshalJSON() ([]byte, error) {
	type alias DayOfWeekCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *DayOfWeekCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DayOfWeekCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidDayOfWeekCollectionFn("%w", err)
	}

	collection := DayOfWeekCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewDayOfWeekCollection returns a validated collection with a new ID, with
// the days put in ISO 8601 order.
func NewDayOfWeekCollection(days []DayOfWeek) (DayOfWeekCollection, error) {
	collection := DayOfWeekCollection{Id: id.Random(), Days: slices.Clone(days)}
	slices.SortFunc(collection.Days, func(a, b DayOfWeek) int { return a.Number() - b.Number() })

	if err := collection.Validate(); err != nil {
		return DayOfWeekCollection{}, err
	}

	return collection, nil
}

// MustNewDayOfWeekCollection is like NewDayOfWeekCollection but panics if it
// is invalid.
func MustNewDayOfWeekCollection(days []DayOfWeek) DayOfWeekCollection {
	collection, err := NewDayOfWeekCollection(days)

	if err != nil {
		panic(err)
	}

	return collection
}
