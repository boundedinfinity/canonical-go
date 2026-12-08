package time

// Source of truth: canonical-entities/docs/measurement/time/quarter-range.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidQuarterRange is wrapped by every QuarterRange error.
	ErrInvalidQuarterRange = errorer.New("invalid quarter range")
	ErrQuarterRangeStart   = errorer.New("start")
	ErrQuarterRangeEnd     = errorer.New("end")
	ErrQuarterRangeOrder   = errorer.New("start must not be after end")

	errInvalidQuarterRangeFn = errorer.Func(ErrInvalidQuarterRange)
	errQuarterRangeStartFn   = errorer.Func(ErrInvalidQuarterRange, ErrQuarterRangeStart)
	errQuarterRangeEndFn     = errorer.Func(ErrInvalidQuarterRange, ErrQuarterRangeEnd)
	errQuarterRangeOrderFn   = errorer.Func(ErrInvalidQuarterRange, ErrQuarterRangeOrder)
)

// QuarterRange is a span of Quarters from a start to an end, both included,
// written Q1/Q4. It does not wrap past Q4.
type QuarterRange struct {
	Start Quarter `json:"start"`
	End   Quarter `json:"end"`
}

// String returns the ISO 8601 interval, e.g. Q1/Q4.
func (this QuarterRange) String() string {
	return this.Start.String() + "/" + this.End.String()
}

// Validate checks every field and returns all failures joined together.
func (this QuarterRange) Validate() error {
	var errs []error

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errQuarterRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errQuarterRangeEndFn("%w", err))
	}

	if this.Start.Validate() == nil && this.End.Validate() == nil && this.Start.Number > this.End.Number {
		errs = append(errs, errQuarterRangeOrderFn("%s is after %s", this.Start, this.End))
	}

	return errorer.Join(errs...)
}

// Before reports whether the quarter is strictly before Start.
func (this QuarterRange) Before(q Quarter) bool {
	return q.Number < this.Start.Number
}

// Contains reports whether the quarter is between Start and End, both included.
func (this QuarterRange) Contains(q Quarter) bool {
	return !this.Before(q) && !this.After(q)
}

// After reports whether the quarter is strictly after End.
func (this QuarterRange) After(q Quarter) bool {
	return q.Number > this.End.Number
}

// Overlaps reports whether the two ranges share at least one quarter.
func (this QuarterRange) Overlaps(other QuarterRange) bool {
	return this.End.Number >= other.Start.Number && other.End.Number >= this.Start.Number
}

// MarshalText implements encoding.TextMarshaler.
func (this QuarterRange) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *QuarterRange) UnmarshalText(b []byte) error {
	r, err := ParseQuarterRange(string(b))

	if err != nil {
		return err
	}

	*this = r
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this QuarterRange) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *QuarterRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidQuarterRangeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseQuarterRange reads the written form in any case, e.g. q1/q4.
func ParseQuarterRange(s string) (QuarterRange, error) {
	parts := strings.Split(s, "/")

	if len(parts) != 2 {
		return QuarterRange{}, errInvalidQuarterRangeFn("%q is not a quarter range", s)
	}

	start, err := ParseQuarter(parts[0])

	if err != nil {
		return QuarterRange{}, errQuarterRangeStartFn("%w", err)
	}

	end, err := ParseQuarter(parts[1])

	if err != nil {
		return QuarterRange{}, errQuarterRangeEndFn("%w", err)
	}

	result := QuarterRange{Start: start, End: end}

	if err := result.Validate(); err != nil {
		return QuarterRange{}, err
	}

	return result, nil
}

// MustParseQuarterRange is like ParseQuarterRange but panics on error.
func MustParseQuarterRange(s string) QuarterRange {
	r, err := ParseQuarterRange(s)

	if err != nil {
		panic(err)
	}

	return r
}

// NewQuarterRange returns a validated QuarterRange.
func NewQuarterRange(start, end Quarter) (QuarterRange, error) {
	r := QuarterRange{Start: start, End: end}

	if err := r.Validate(); err != nil {
		return QuarterRange{}, err
	}

	return r, nil
}

// MustNewQuarterRange is like NewQuarterRange but panics if it is invalid.
func MustNewQuarterRange(start, end Quarter) QuarterRange {
	r, err := NewQuarterRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
