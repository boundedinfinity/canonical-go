package time

// Source of truth: canonical-entities/docs/measurement/time/week.md

import (
	"encoding/json"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidWeek is wrapped by every Week error.
	ErrInvalidWeek  = errorer.New("invalid week")
	ErrWeekFirstDay = errorer.New("first-day")

	errInvalidWeekFn  = errorer.Func(ErrInvalidWeek)
	errWeekFirstDayFn = errorer.Func(ErrInvalidWeek, ErrWeekFirstDay)
)

// DefaultWeek is the week starting on Monday. It equals the zero Week.
var DefaultWeek = Week{FirstDay: optioner.Some(Monday)}

// Week is the seven days of a week, in order, from a first day. The first day
// is Monday unless another day is given.
type Week struct {
	FirstDay optioner.Option[DayOfWeek] `json:"first-day,omitzero"`
}

// First returns the first day of the week, FirstDay or Monday when not
// present.
func (this Week) First() DayOfWeek {
	return this.FirstDay.OrElse(Monday)
}

// Last returns the last day of the week, the day before First.
func (this Week) Last() DayOfWeek {
	return DaysOfWeek[(this.First().Number()-2+7)%7]
}

// Days returns all seven days in order, starting with First.
func (this Week) Days() []DayOfWeek {
	first := this.First().Number()
	days := make([]DayOfWeek, 7)

	for i := range days {
		days[i] = DaysOfWeek[(first-1+i)%7]
	}

	return days
}

// Position returns the day's place in the week, 1 (First) through 7 (Last), or
// 0 when the day is invalid.
func (this Week) Position(d DayOfWeek) int {
	if d.Validate() != nil {
		return 0
	}

	return (d.Number()-this.First().Number()+7)%7 + 1
}

// Compare returns -1, 0 or 1 as a comes before, is the same as or comes after
// b by Position.
func (this Week) Compare(a, b DayOfWeek) int {
	switch pa, pb := this.Position(a), this.Position(b); {
	case pa < pb:
		return -1
	case pa > pb:
		return 1
	default:
		return 0
	}
}

// Equal reports whether the two weeks start on the same day, so a Week with no
// FirstDay equals one whose FirstDay is Monday.
func (this Week) Equal(other Week) bool {
	return this.First().Name == other.First().Name
}

// Validate checks every field and returns all failures joined together.
func (this Week) Validate() error {
	var errs []error

	if this.FirstDay.Defined() {
		if err := this.FirstDay.Get().Validate(); err != nil {
			errs = append(errs, errWeekFirstDayFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Week) MarshalJSON() ([]byte, error) {
	type alias Week
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Week.
// The receiver is unchanged on error or JSON null.
func (this *Week) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Week
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidWeekFn("%w", err)
	}

	week := Week(decoded)

	if err := week.Validate(); err != nil {
		return err
	}

	*this = week
	return nil
}

// NewWeek returns a validated Week starting on firstDay. An empty firstDay
// means Monday.
func NewWeek(firstDay optioner.Option[DayOfWeek]) (Week, error) {
	week := Week{FirstDay: firstDay}

	if err := week.Validate(); err != nil {
		return Week{}, err
	}

	return week, nil
}

// MustNewWeek is like NewWeek but panics if the Week is invalid.
func MustNewWeek(firstDay optioner.Option[DayOfWeek]) Week {
	week, err := NewWeek(firstDay)

	if err != nil {
		panic(err)
	}

	return week
}
