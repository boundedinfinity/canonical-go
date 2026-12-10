package time

// Source of truth: canonical-entities/docs/measurement/time/time-range.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidTimeRange is wrapped by every TimeRange error.
	ErrInvalidTimeRange = errorer.New("invalid time range")
	ErrTimeRangeStart   = errorer.New("start")
	ErrTimeRangeEnd     = errorer.New("end")
	ErrTimeRangeOrder   = errorer.New("start must not be after end")

	errInvalidTimeRangeFn = errorer.Func(ErrInvalidTimeRange)
	errTimeRangeStartFn   = errorer.Func(ErrInvalidTimeRange, ErrTimeRangeStart)
	errTimeRangeEndFn     = errorer.Func(ErrInvalidTimeRange, ErrTimeRangeEnd)
	errTimeRangeOrderFn   = errorer.Func(ErrInvalidTimeRange, ErrTimeRangeOrder)
)

// TimeRange is a span of Times of day from a start to an end, both included,
// e.g. 09:00:00-05:00/17:00:00-05:00. It does not wrap past midnight.
type TimeRange struct {
	Start Time `json:"start"`
	End   Time `json:"end"`
}

// String returns the ISO 8601 interval.
func (this TimeRange) String() string {
	return this.Start.String() + "/" + this.End.String()
}

// Validate checks every field and returns all failures joined together.
func (this TimeRange) Validate() error {
	var errs []error

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errTimeRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errTimeRangeEndFn("%w", err))
	}

	if this.Start.instant().After(this.End.instant()) {
		errs = append(errs, errTimeRangeOrderFn("%s is after %s", this.Start, this.End))
	}

	return errorer.Join(errs...)
}

// Before reports whether the time is strictly before Start.
func (this TimeRange) Before(t Time) bool {
	return t.instant().Before(this.Start.instant())
}

// Contains reports whether the time is between Start and End, both included.
func (this TimeRange) Contains(t Time) bool {
	return !this.Before(t) && !this.After(t)
}

// After reports whether the time is strictly after End.
func (this TimeRange) After(t Time) bool {
	return t.instant().After(this.End.instant())
}

// Overlaps reports whether the two ranges share at least one instant.
func (this TimeRange) Overlaps(other TimeRange) bool {
	return !this.End.instant().Before(other.Start.instant()) && !other.End.instant().Before(this.Start.instant())
}

// MarshalText implements encoding.TextMarshaler.
func (this TimeRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *TimeRange) UnmarshalText(b []byte) error {
	r, err := ParseTimeRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this TimeRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *TimeRange) UnmarshalJSON(data []byte) error {
	if data == nil || string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidTimeRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseTimeRange reads the written form into a TimeRange. It fails if the
// string does not match the format or the first time is after the second.
func ParseTimeRange(s string) (TimeRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return TimeRange{}, errInvalidTimeRangeFn("%q is not a time range", s)
	}

	start, err := ParseTime(parts[0])

	if err != nil {
		return TimeRange{}, errTimeRangeStartFn("%w", err)
	}

	end, err := ParseTime(parts[1])

	if err != nil {
		return TimeRange{}, errTimeRangeEndFn("%w", err)
	}

	result := TimeRange{Start: start, End: end}

	if err := result.Validate(); err != nil {
		return TimeRange{}, err
	}

	return result, nil
}

// MustParseTimeRange is like ParseTimeRange but panics on error.
func MustParseTimeRange(s string) TimeRange {
	r, err := ParseTimeRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewTimeRange returns a validated TimeRange.
func NewTimeRange(start, end Time) (TimeRange, error) {
	r := TimeRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return TimeRange{}, err
	}

	return r, nil
}

// MustNewTimeRange is like NewTimeRange but panics if it is invalid.
func MustNewTimeRange(start, end Time) TimeRange {
	r, err := NewTimeRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
