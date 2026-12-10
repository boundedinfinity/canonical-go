package time

// Source of truth: canonical-entities/docs/measurement/time/date-range.md

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidDateRange is wrapped by every DateRange error.
	ErrInvalidDateRange  = errorer.New("invalid date range")
	ErrDateRangeStart    = errorer.New("start")
	ErrDateRangeEnd      = errorer.New("end")
	ErrDateRangeRequired = errorer.New("start or end required")
	ErrDateRangeOrder    = errorer.New("start must not be after end")
	ErrDateRangeOpen     = errorer.New("range needs both ends")

	errInvalidDateRangeFn  = errorer.Func(ErrInvalidDateRange)
	errDateRangeStartFn    = errorer.Func(ErrInvalidDateRange, ErrDateRangeStart)
	errDateRangeEndFn      = errorer.Func(ErrInvalidDateRange, ErrDateRangeEnd)
	errDateRangeRequiredFn = errorer.Func(ErrInvalidDateRange, ErrDateRangeRequired)
	errDateRangeOrderFn    = errorer.Func(ErrInvalidDateRange, ErrDateRangeOrder)
	errDateRangeOpenFn     = errorer.Func(ErrInvalidDateRange, ErrDateRangeOpen)
)

// DateRange is a span of calendar days from a start Date to an end Date, both
// included, e.g. 2026-01-01/2026-12-31. Either end can be left open.
type DateRange struct {
	Start optioner.Option[Date] `json:"start,omitzero"`
	End   optioner.Option[Date] `json:"end,omitzero"`
}

// String returns the ISO 8601 interval, with .. for an open end.
func (this DateRange) String() string {
	start := ".."
	end := ".."

	if this.Start.Defined() {
		start = this.Start.Get().String()
	}

	if this.End.Defined() {
		end = this.End.Get().String()
	}

	return start + "/" + end
}

// Validate checks every field and returns all failures joined together.
func (this DateRange) Validate() error {
	var errs []error

	if this.Start.Defined() {
		if err := this.Start.Get().Validate(); err != nil {
			errs = append(errs, errDateRangeStartFn("%w", err))
		}
	}

	if this.End.Defined() {
		if err := this.End.Get().Validate(); err != nil {
			errs = append(errs, errDateRangeEndFn("%w", err))
		}
	}

	if !this.Start.Defined() && !this.End.Defined() {
		errs = append(errs, errDateRangeRequiredFn("must have a start, an end, or both"))
	}

	if this.Start.Defined() && this.End.Defined() && this.Start.Get().Compare(this.End.Get()) > 0 {
		errs = append(errs, errDateRangeOrderFn("%s is after %s", this.Start.Get(), this.End.Get()))
	}

	return errorer.Join(errs...)
}

// Contains reports whether the date falls within the range, ends included. An
// open end has no limit on that side.
func (this DateRange) Contains(d Date) bool {
	return !this.Before(d) && !this.After(d)
}

// Before reports whether the date is strictly before Start. It is always false
// when there is no Start.
func (this DateRange) Before(d Date) bool {
	return this.Start.Defined() && d.Compare(this.Start.Get()) < 0
}

// After reports whether the date is strictly after End. It is always false
// when there is no End.
func (this DateRange) After(d Date) bool {
	return this.End.Defined() && d.Compare(this.End.Get()) > 0
}

// Overlaps reports whether the two ranges share at least one day. Both ends
// are included, so ranges that only touch at an endpoint overlap.
func (this DateRange) Overlaps(other DateRange) bool {
	if this.End.Defined() && other.Start.Defined() && this.End.Get().Compare(other.Start.Get()) < 0 {
		return false
	}

	if other.End.Defined() && this.Start.Defined() && other.End.Get().Compare(this.Start.Get()) < 0 {
		return false
	}

	return true
}

// Days returns the number of days in the range, ends included. It fails if
// either end is open.
func (this DateRange) Days() (int, error) {
	if !this.Start.Defined() || !this.End.Defined() {
		return 0, errDateRangeOpenFn("range needs both ends")
	}

	span := this.End.Get().Time().Sub(this.Start.Get().Time())

	return int(span/(24*time.Hour)) + 1, nil
}

// MarshalText implements encoding.TextMarshaler.
func (this DateRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *DateRange) UnmarshalText(b []byte) error {
	r, err := ParseDateRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this DateRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *DateRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidDateRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseDateRange reads the written form, e.g. 2026-01-01/.., into a DateRange.
func ParseDateRange(s string) (DateRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return DateRange{}, errInvalidDateRangeFn("%q is not a date range", s)
	}

	var result DateRange

	if parts[0] != ".." {
		start, err := ParseDate(parts[0])

		if err != nil {
			return DateRange{}, errDateRangeStartFn("%w", err)
		}

		result.Start = optioner.Some(start)
	}

	if parts[1] != ".." {
		end, err := ParseDate(parts[1])

		if err != nil {
			return DateRange{}, errDateRangeEndFn("%w", err)
		}

		result.End = optioner.Some(end)
	}

	if err := result.Validate(); err != nil {
		return DateRange{}, err
	}

	return result, nil
}

// MustParseDateRange is like ParseDateRange but panics on error.
func MustParseDateRange(s string) DateRange {
	r, err := ParseDateRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewDateRange returns a validated DateRange.
func NewDateRange(start, end optioner.Option[Date]) (DateRange, error) {
	r := DateRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return DateRange{}, err
	}

	return r, nil
}

// MustNewDateRange is like NewDateRange but panics if the range is invalid.
func MustNewDateRange(start, end optioner.Option[Date]) DateRange {
	r, err := NewDateRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
