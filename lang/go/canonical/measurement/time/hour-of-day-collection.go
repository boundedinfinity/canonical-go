package time

// Source of truth: canonical-entities/docs/measurement/time/hour-of-day-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidHourOfDayCollection is wrapped by every HourOfDayCollection
	// error.
	ErrInvalidHourOfDayCollection   = errorer.New("invalid hour of day collection")
	ErrHourOfDayCollectionHours     = errorer.New("hours")
	ErrHourOfDayCollectionDuplicate = errorer.New("each hour must be unique")

	errInvalidHourOfDayCollectionFn   = errorer.Func(ErrInvalidHourOfDayCollection)
	errHourOfDayCollectionIdFn        = errorer.Func(ErrInvalidHourOfDayCollection, id.ErrInvalid)
	errHourOfDayCollectionHoursFn     = errorer.Func(ErrInvalidHourOfDayCollection, ErrHourOfDayCollectionHours)
	errHourOfDayCollectionDuplicateFn = errorer.Func(ErrInvalidHourOfDayCollection, ErrHourOfDayCollectionHours, ErrHourOfDayCollectionDuplicate)
)

// HourOfDayCollection is a set of Hours of Day kept in ascending order from
// midnight with each hour at most once.
type HourOfDayCollection struct {
	Id    id.ID       `json:"id"`
	Hours []HourOfDay `json:"hours"`
}

// Validate checks every field and returns all failures joined together.
func (this HourOfDayCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHourOfDayCollectionIdFn("%w", err))
	}

	seen := map[int]int{}

	for i, hour := range this.Hours {
		if err := hour.Validate(); err != nil {
			errs = append(errs, errHourOfDayCollectionHoursFn("[%d] %w", i, err))
			continue
		}

		if j, ok := seen[hour.Hour]; ok {
			errs = append(errs, errHourOfDayCollectionDuplicateFn("%s repeats [%d]", hour, j))
		} else {
			seen[hour.Hour] = i
		}
	}

	return errorer.Join(errs...)
}

// AddHour adds the hour to Hours, keeping ascending order.
func (this *HourOfDayCollection) AddHour(h HourOfDay) error {
	if err := h.Validate(); err != nil {
		return err
	}

	if this.has(h.Hour) {
		return nil
	}

	this.Hours = append(this.Hours, h)
	slices.SortFunc(this.Hours, func(a, b HourOfDay) int { return a.Hour - b.Hour })

	return nil
}

// AddRange adds every hour from start to end, both included. When start comes
// after end the range wraps past midnight. It adds nothing if either hour is
// invalid.
func (this *HourOfDayCollection) AddRange(start, end HourOfDay) error {
	if err := start.Validate(); err != nil {
		return errHourOfDayCollectionHoursFn("%w", err)
	}

	if err := end.Validate(); err != nil {
		return errHourOfDayCollectionHoursFn("%w", err)
	}

	number := start.Hour

	for {
		if err := this.AddHour(HourOfDay{Hour: number}); err != nil {
			return err
		}

		if number == end.Hour {
			return nil
		}

		number = (number + 1) % 24
	}
}

// Before reports whether the hour comes before every hour in Hours.
func (this HourOfDayCollection) Before(h HourOfDay) bool {
	if len(this.Hours) == 0 || h.Validate() != nil {
		return false
	}

	return h.Hour < this.Hours[0].Hour
}

// After reports whether the hour comes after every hour in Hours.
func (this HourOfDayCollection) After(h HourOfDay) bool {
	if len(this.Hours) == 0 || h.Validate() != nil {
		return false
	}

	return h.Hour > this.Hours[len(this.Hours)-1].Hour
}

func (this HourOfDayCollection) has(number int) bool {
	return slices.ContainsFunc(this.Hours, func(h HourOfDay) bool { return h.Hour == number })
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayCollection) MarshalJSON() ([]byte, error) {
	type alias HourOfDayCollection
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HourOfDayCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDayCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHourOfDayCollectionFn("%w", err)
	}

	collection := HourOfDayCollection(decoded)

	if err := collection.Validate(); err != nil {
		return err
	}

	*this = collection
	return nil
}

// NewHourOfDayCollection returns a validated collection with a new ID, in
// ascending order.
func NewHourOfDayCollection(hours []HourOfDay) (HourOfDayCollection, error) {
	collection := HourOfDayCollection{Id: id.Random(), Hours: slices.Clone(hours)}
	slices.SortFunc(collection.Hours, func(a, b HourOfDay) int { return a.Hour - b.Hour })

	if err := collection.Validate(); err != nil {
		return HourOfDayCollection{}, err
	}

	return collection, nil
}

// MustNewHourOfDayCollection is like NewHourOfDayCollection but panics if it
// is invalid.
func MustNewHourOfDayCollection(hours []HourOfDay) HourOfDayCollection {
	collection, err := NewHourOfDayCollection(hours)

	if err != nil {
		panic(err)
	}

	return collection
}
