package time

// Source of truth: domain-model/measurement/time/day-of-week-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidDayOfWeekCollection is wrapped by every DayOfWeekCollection
	// validation error. The field sentinel ErrDays is shared with Duration.
	ErrInvalidDayOfWeekCollection = errorer.New("invalid day of week collection")
	ErrDuplicateDay               = errorer.New("duplicate day")

	errDayOfWeekCollectionDaysFn      = errorer.Func(ErrInvalidDayOfWeekCollection, ErrDays)
	errDayOfWeekCollectionDuplicateFn = errorer.Func(ErrInvalidDayOfWeekCollection, ErrDays, ErrDuplicateDay)
	errDayOfWeekCollectionIdFn        = errorer.Func(ErrInvalidDayOfWeekCollection, id.ErrInvalid)
)

// DayOfWeekCollection is a set of days of the week, e.g. a business's working
// days. Days are kept in ISO 8601 order (Monday first), each at most once.
type DayOfWeekCollection struct {
	Id   id.ID       `json:"id"`
	Days []DayOfWeek `json:"days"`
}

// AddDay adds d to Days, keeping ISO 8601 order. Adding a day that is
// already present does nothing. It returns an error wrapping
// ErrInvalidDayOfWeek if d is invalid.
func (this *DayOfWeekCollection) AddDay(d DayOfWeek) error {
	if err := d.Validate(); err != nil {
		return err
	}

	if slices.Contains(this.Days, d) {
		return nil
	}

	i := slices.IndexFunc(this.Days, func(other DayOfWeek) bool { return other > d })

	if i < 0 {
		i = len(this.Days)
	}

	this.Days = slices.Insert(this.Days, i, d)
	return nil
}

// AddRange adds every day from start to end, inclusive. If start comes after
// end, the range wraps past Sunday: Friday to Monday adds Friday, Saturday,
// Sunday, and Monday. It returns an error wrapping ErrInvalidDayOfWeek, and
// adds nothing, if either day is invalid.
func (this *DayOfWeekCollection) AddRange(start, end DayOfWeek) error {
	if err := start.Validate(); err != nil {
		return err
	}

	if err := end.Validate(); err != nil {
		return err
	}

	for d := start; ; d = d%7 + 1 {
		this.AddDay(d)

		if d == end {
			return nil
		}
	}
}

// Before reports whether d comes before every day in Days, i.e. before the
// earliest one. It is false when Days is empty or d is invalid.
func (this DayOfWeekCollection) Before(d DayOfWeek) bool {
	return d.Validate() == nil && len(this.Days) > 0 && d < slices.Min(this.Days)
}

// After reports whether d comes after every day in Days, i.e. after the
// latest one. It is false when Days is empty or d is invalid.
func (this DayOfWeekCollection) After(d DayOfWeek) bool {
	return d.Validate() == nil && len(this.Days) > 0 && d > slices.Max(this.Days)
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidDayOfWeekCollection and ErrDays. An invalid day
// also wraps ErrInvalidDayOfWeek, and a repeated day ErrDuplicateDay.
func (this DayOfWeekCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errDayOfWeekCollectionIdFn("%w", err))
	}
	var seen [8]bool

	for _, d := range this.Days {
		if err := d.Validate(); err != nil {
			errs = append(errs, errDayOfWeekCollectionDaysFn("%w", err))
			continue
		}

		if seen[d] {
			errs = append(errs, errDayOfWeekCollectionDuplicateFn("%s", d))
		}

		seen[d] = true
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler. An empty DayOfWeekCollection encodes
// its Days as [] rather than null.
func (this DayOfWeekCollection) MarshalJSON() ([]byte, error) {
	type alias DayOfWeekCollection

	if this.Days == nil {
		this.Days = []DayOfWeek{}
	}

	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DayOfWeekCollection. A JSON null leaves the DayOfWeekCollection unchanged.
func (this *DayOfWeekCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DayOfWeekCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	r := DayOfWeekCollection(decoded)

	if err := r.Validate(); err != nil {
		return err
	}

	*this = r
	return nil
}

// NewDayOfWeekCollection returns a DayOfWeekCollection holding days, in ISO
// 8601 order with repeats removed. It returns an error wrapping
// ErrInvalidDayOfWeek if any day is invalid.
func NewDayOfWeekCollection(days ...DayOfWeek) (DayOfWeekCollection, error) {
	r := DayOfWeekCollection{Id: id.New()}

	for _, d := range days {
		if err := r.AddDay(d); err != nil {
			return DayOfWeekCollection{}, err
		}
	}

	return r, nil
}

// MustNewDayOfWeekCollection is like NewDayOfWeekCollection but panics if any
// day is invalid.
func MustNewDayOfWeekCollection(days ...DayOfWeek) DayOfWeekCollection {
	r, err := NewDayOfWeekCollection(days...)

	if err != nil {
		panic(err)
	}

	return r
}
