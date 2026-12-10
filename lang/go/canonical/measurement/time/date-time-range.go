package time

// Source of truth: canonical-entities/docs/measurement/time/date-time-range.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidDateTimeRange is wrapped by every DateTimeRange error.
	ErrInvalidDateTimeRange = errorer.New("invalid date time range")
	ErrDateTimeRangeStart   = errorer.New("start")
	ErrDateTimeRangeEnd     = errorer.New("end")
	ErrDateTimeRangeOrder   = errorer.New("start must not be after end")

	errInvalidDateTimeRangeFn = errorer.Func(ErrInvalidDateTimeRange)
	errDateTimeRangeStartFn   = errorer.Func(ErrInvalidDateTimeRange, ErrDateTimeRangeStart)
	errDateTimeRangeEndFn     = errorer.Func(ErrInvalidDateTimeRange, ErrDateTimeRangeEnd)
	errDateTimeRangeOrderFn   = errorer.Func(ErrInvalidDateTimeRange, ErrDateTimeRangeOrder)
)

// DateTimeRange is a span of DateTimes from a start to an end, both included,
// e.g. 2026-12-02T14:30:00Z/2026-12-02T15:30:00Z.
type DateTimeRange struct {
	Start DateTime `json:"start"`
	End   DateTime `json:"end"`
}

// String returns the ISO 8601 interval.
func (this DateTimeRange) String() string {
	return this.Start.String() + "/" + this.End.String()
}

// Validate checks every field and returns all failures joined together.
func (this DateTimeRange) Validate() error {
	var errs []error

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errDateTimeRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errDateTimeRangeEndFn("%w", err))
	}

	if err := this.Start.Validate(); err == nil {
		if err := this.End.Validate(); err == nil && this.Start.Compare(this.End) > 0 {
			errs = append(errs, errDateTimeRangeOrderFn("%s is after %s", this.Start, this.End))
		}
	}

	return errorer.Join(errs...)
}

// Before reports whether the moment is strictly before Start.
func (this DateTimeRange) Before(d DateTime) bool {
	return d.Compare(this.Start) < 0
}

// Contains reports whether the moment is between Start and End, both included.
func (this DateTimeRange) Contains(d DateTime) bool {
	return !this.Before(d) && !this.After(d)
}

// After reports whether the moment is strictly after End.
func (this DateTimeRange) After(d DateTime) bool {
	return d.Compare(this.End) > 0
}

// Overlaps reports whether the two ranges share at least one instant.
func (this DateTimeRange) Overlaps(other DateTimeRange) bool {
	return this.End.Compare(other.Start) >= 0 && other.End.Compare(this.Start) >= 0
}

// MarshalText implements encoding.TextMarshaler.
func (this DateTimeRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *DateTimeRange) UnmarshalText(b []byte) error {
	r, err := ParseDateTimeRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this DateTimeRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *DateTimeRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidDateTimeRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseDateTimeRange reads the written form into a DateTimeRange. It fails if
// the string doesn't match the format or the first moment is after the second.
func ParseDateTimeRange(s string) (DateTimeRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return DateTimeRange{}, errInvalidDateTimeRangeFn("%q is not a date time range", s)
	}

	start, err := ParseDateTime(parts[0])

	if err != nil {
		return DateTimeRange{}, errDateTimeRangeStartFn("%w", err)
	}

	end, err := ParseDateTime(parts[1])

	if err != nil {
		return DateTimeRange{}, errDateTimeRangeEndFn("%w", err)
	}

	result := DateTimeRange{Start: start, End: end}

	if err := result.Validate(); err != nil {
		return DateTimeRange{}, err
	}

	return result, nil
}

// MustParseDateTimeRange is like ParseDateTimeRange but panics on error.
func MustParseDateTimeRange(s string) DateTimeRange {
	r, err := ParseDateTimeRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewDateTimeRange returns a validated DateTimeRange.
func NewDateTimeRange(start, end DateTime) (DateTimeRange, error) {
	r := DateTimeRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return DateTimeRange{}, err
	}

	return r, nil
}

// MustNewDateTimeRange is like NewDateTimeRange but panics if it is invalid.
func MustNewDateTimeRange(start, end DateTime) DateTimeRange {
	r, err := NewDateTimeRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
