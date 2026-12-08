package time

// Source of truth: canonical-entities/docs/measurement/time/year-range.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidYearRange is wrapped by every YearRange error.
	ErrInvalidYearRange = errorer.New("invalid year range")
	ErrYearRangeStart   = errorer.New("start")
	ErrYearRangeEnd     = errorer.New("end")
	ErrYearRangeOrder   = errorer.New("start must not be after end")
	ErrYearRangeOpen    = errorer.New("both ends cannot be open")

	errInvalidYearRangeFn = errorer.Func(ErrInvalidYearRange)
	errYearRangeStartFn   = errorer.Func(ErrInvalidYearRange, ErrYearRangeStart)
	errYearRangeEndFn     = errorer.Func(ErrInvalidYearRange, ErrYearRangeEnd)
	errYearRangeOrderFn   = errorer.Func(ErrInvalidYearRange, ErrYearRangeOrder)
	errYearRangeOpenFn    = errorer.Func(ErrInvalidYearRange, ErrYearRangeOpen)
)

// YearRange is a span of Years from a start to an end, both included, e.g.
// 2026/2028. Either end can be left open.
type YearRange struct {
	Start optioner.Option[Year] `json:"start,omitzero"`
	End   optioner.Option[Year] `json:"end,omitzero"`
}

// String returns the ISO 8601 interval, with .. for an open end.
func (this YearRange) String() string {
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
func (this YearRange) Validate() error {
	var errs []error

	if this.Start.Defined() {
		if err := this.Start.Get().Validate(); err != nil {
			errs = append(errs, errYearRangeStartFn("%w", err))
		}
	}

	if this.End.Defined() {
		if err := this.End.Get().Validate(); err != nil {
			errs = append(errs, errYearRangeEndFn("%w", err))
		}
	}

	if !this.Start.Defined() && !this.End.Defined() {
		errs = append(errs, errYearRangeOpenFn("must have a start, an end, or both"))
	}

	if this.Start.Defined() && this.End.Defined() && this.Start.Get().Compare(this.End.Get()) > 0 {
		errs = append(errs, errYearRangeOrderFn("%s is after %s", this.Start.Get(), this.End.Get()))
	}

	return errorer.Join(errs...)
}

// Contains reports whether the year falls within the range, ends included. An
// open end has no limit on that side.
func (this YearRange) Contains(y Year) bool {
	return !this.Before(y) && !this.After(y)
}

// Before reports whether the year is strictly before Start. It is always false
// when there is no Start.
func (this YearRange) Before(y Year) bool {
	return this.Start.Defined() && y.Compare(this.Start.Get()) < 0
}

// After reports whether the year is strictly after End. It is always false
// when there is no End.
func (this YearRange) After(y Year) bool {
	return this.End.Defined() && y.Compare(this.End.Get()) > 0
}

// Overlaps reports whether the two ranges share at least one year. A missing
// end extends without limit.
func (this YearRange) Overlaps(other YearRange) bool {
	if this.End.Defined() && other.Start.Defined() && this.End.Get().Compare(other.Start.Get()) < 0 {
		return false
	}

	if other.End.Defined() && this.Start.Defined() && other.End.Get().Compare(this.Start.Get()) < 0 {
		return false
	}

	return true
}

// MarshalText implements encoding.TextMarshaler.
func (this YearRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *YearRange) UnmarshalText(b []byte) error {
	r, err := ParseYearRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this YearRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *YearRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidYearRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseYearRange reads the written form, e.g. 2026/.., into a YearRange.
func ParseYearRange(s string) (YearRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return YearRange{}, errInvalidYearRangeFn("%q is not a year range", s)
	}

	var result YearRange

	if parts[0] != ".." {
		start, err := ParseYear(parts[0])

		if err != nil {
			return YearRange{}, errYearRangeStartFn("%w", err)
		}

		result.Start = optioner.Some(start)
	}

	if parts[1] != ".." {
		end, err := ParseYear(parts[1])

		if err != nil {
			return YearRange{}, errYearRangeEndFn("%w", err)
		}

		result.End = optioner.Some(end)
	}

	if err := result.Validate(); err != nil {
		return YearRange{}, err
	}

	return result, nil
}

// MustParseYearRange is like ParseYearRange but panics on error.
func MustParseYearRange(s string) YearRange {
	r, err := ParseYearRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewYearRange returns a validated YearRange.
func NewYearRange(start, end optioner.Option[Year]) (YearRange, error) {
	r := YearRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return YearRange{}, err
	}

	return r, nil
}

// MustNewYearRange is like NewYearRange but panics if the range is invalid.
func MustNewYearRange(start, end optioner.Option[Year]) YearRange {
	r, err := NewYearRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
