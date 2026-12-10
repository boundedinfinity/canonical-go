package time

// Source of truth: canonical-entities/docs/measurement/time/hour-of-day-range.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidHourOfDayRange is wrapped by every HourOfDayRange error.
	ErrInvalidHourOfDayRange = errorer.New("invalid hour of day range")
	ErrHourOfDayRangeStart   = errorer.New("start")
	ErrHourOfDayRangeEnd     = errorer.New("end")
	ErrHourOfDayRangeOrder   = errorer.New("start must not be after end")

	errInvalidHourOfDayRangeFn = errorer.Func(ErrInvalidHourOfDayRange)
	errHourOfDayRangeIdFn      = errorer.Func(ErrInvalidHourOfDayRange, id.ErrInvalid)
	errHourOfDayRangeStartFn   = errorer.Func(ErrInvalidHourOfDayRange, ErrHourOfDayRangeStart)
	errHourOfDayRangeEndFn     = errorer.Func(ErrInvalidHourOfDayRange, ErrHourOfDayRangeEnd)
	errHourOfDayRangeOrderFn   = errorer.Func(ErrInvalidHourOfDayRange, ErrHourOfDayRangeOrder)
)

// HourOfDayRange is a span of Hours of Day from a start to an end, both
// included, e.g. 9 through 17. It does not wrap past midnight.
type HourOfDayRange struct {
	Id    id.ID     `json:"id"`
	Start HourOfDay `json:"start"`
	End   HourOfDay `json:"end"`
}

// Validate checks every field and returns all failures joined together.
func (this HourOfDayRange) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHourOfDayRangeIdFn("%w", err))
	}

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errHourOfDayRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errHourOfDayRangeEndFn("%w", err))
	}

	if this.Start.Validate() == nil && this.End.Validate() == nil && this.Start.Hour > this.End.Hour {
		errs = append(errs, errHourOfDayRangeOrderFn("%s is after %s", this.Start, this.End))
	}

	return errorer.Join(errs...)
}

// Contains reports whether the hour is between Start and End, both included.
func (this HourOfDayRange) Contains(h HourOfDay) bool {
	return !this.Before(h) && !this.After(h)
}

// Before reports whether the hour is strictly before Start.
func (this HourOfDayRange) Before(h HourOfDay) bool {
	return h.Hour < this.Start.Hour
}

// After reports whether the hour is strictly after End.
func (this HourOfDayRange) After(h HourOfDay) bool {
	return h.Hour > this.End.Hour
}

// Overlaps reports whether the two ranges share at least one hour.
func (this HourOfDayRange) Overlaps(other HourOfDayRange) bool {
	return this.End.Hour >= other.Start.Hour && other.End.Hour >= this.Start.Hour
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDayRange) MarshalJSON() ([]byte, error) {
	type alias HourOfDayRange
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HourOfDayRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDayRange
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHourOfDayRangeFn("%w", err)
	}

	r := HourOfDayRange(decoded)

	if err := r.Validate(); err != nil {
		return err
	}

	*this = r
	return nil
}

// NewHourOfDayRange returns a validated HourOfDayRange with a new ID.
func NewHourOfDayRange(start, end HourOfDay) (HourOfDayRange, error) {
	r := HourOfDayRange{Id: id.Random(), Start: start, End: end}

	if err := r.Validate(); err != nil {
		return HourOfDayRange{}, err
	}

	return r, nil
}

// MustNewHourOfDayRange is like NewHourOfDayRange but panics if it is invalid.
func MustNewHourOfDayRange(start, end HourOfDay) HourOfDayRange {
	r, err := NewHourOfDayRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
