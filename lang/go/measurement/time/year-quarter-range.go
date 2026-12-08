package time

// Source of truth: canonical-entities/docs/measurement/time/year-quarter-range.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearQuarterRange is wrapped by every YearQuarterRange error.
	ErrInvalidYearQuarterRange = errorer.New("invalid year quarter range")
	ErrYearQuarterRangeStart   = errorer.New("start")
	ErrYearQuarterRangeEnd     = errorer.New("end")
	ErrYearQuarterRangeOrder   = errorer.New("start must not be after end")

	errInvalidYearQuarterRangeFn = errorer.Func(ErrInvalidYearQuarterRange)
	errYearQuarterRangeStartFn   = errorer.Func(ErrInvalidYearQuarterRange, ErrYearQuarterRangeStart)
	errYearQuarterRangeEndFn     = errorer.Func(ErrInvalidYearQuarterRange, ErrYearQuarterRangeEnd)
	errYearQuarterRangeOrderFn   = errorer.Func(ErrInvalidYearQuarterRange, ErrYearQuarterRangeOrder)
)

// YearQuarterRange is a span of YearQuarters from a start to an end, both
// included, written 2026-Q2/2028-Q1. A range covers every consecutive quarter
// between its ends, across years.
type YearQuarterRange struct {
	Start YearQuarter `json:"start"`
	End   YearQuarter `json:"end"`
}

// String returns the ISO 8601 interval.
func (this YearQuarterRange) String() string {
	return this.Start.String() + "/" + this.End.String()
}

// Validate checks every field and returns all failures joined together.
func (this YearQuarterRange) Validate() error {
	var errs []error

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errYearQuarterRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errYearQuarterRangeEndFn("%w", err))
	}

	if this.Start.Validate() == nil && this.End.Validate() == nil && this.Start.Compare(this.End) > 0 {
		errs = append(errs, errYearQuarterRangeOrderFn("%s is after %s", this.Start, this.End))
	}

	return errorer.Join(errs...)
}

// Before reports whether the year quarter is strictly before Start.
func (this YearQuarterRange) Before(yq YearQuarter) bool {
	return yq.Compare(this.Start) < 0
}

// Contains reports whether the year quarter is between Start and End, both
// included.
func (this YearQuarterRange) Contains(yq YearQuarter) bool {
	return !this.Before(yq) && !this.After(yq)
}

// After reports whether the year quarter is strictly after End.
func (this YearQuarterRange) After(yq YearQuarter) bool {
	return yq.Compare(this.End) > 0
}

// Overlaps reports whether the two ranges share at least one year quarter.
func (this YearQuarterRange) Overlaps(other YearQuarterRange) bool {
	return this.End.Compare(other.Start) >= 0 && other.End.Compare(this.Start) >= 0
}

// MarshalText implements encoding.TextMarshaler.
func (this YearQuarterRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *YearQuarterRange) UnmarshalText(b []byte) error {
	r, err := ParseYearQuarterRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *YearQuarterRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidYearQuarterRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseYearQuarterRange reads the written form, e.g. 2026-Q2/2028-Q1.
func ParseYearQuarterRange(s string) (YearQuarterRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return YearQuarterRange{}, errInvalidYearQuarterRangeFn("%q is not a year quarter range", s)
	}

	start, err := ParseYearQuarter(parts[0])

	if err != nil {
		return YearQuarterRange{}, errYearQuarterRangeStartFn("%w", err)
	}

	end, err := ParseYearQuarter(parts[1])

	if err != nil {
		return YearQuarterRange{}, errYearQuarterRangeEndFn("%w", err)
	}

	result := YearQuarterRange{Start: start, End: end}

	if err := result.Validate(); err != nil {
		return YearQuarterRange{}, err
	}

	return result, nil
}

// MustParseYearQuarterRange is like ParseYearQuarterRange but panics on error.
func MustParseYearQuarterRange(s string) YearQuarterRange {
	r, err := ParseYearQuarterRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewYearQuarterRange returns a validated YearQuarterRange.
func NewYearQuarterRange(start, end YearQuarter) (YearQuarterRange, error) {
	r := YearQuarterRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return YearQuarterRange{}, err
	}

	return r, nil
}

// MustNewYearQuarterRange is like NewYearQuarterRange but panics if invalid.
func MustNewYearQuarterRange(start, end YearQuarter) YearQuarterRange {
	r, err := NewYearQuarterRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
