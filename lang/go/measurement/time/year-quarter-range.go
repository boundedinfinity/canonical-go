package time

// Source of truth: domain-model/measurement/time/year-quarter-range.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearQuarterRange is wrapped by every YearQuarterRange
	// validation error. The field sentinels (ErrStart, ErrEnd, ErrOrder) are
	// shared with DateTimeRange.
	ErrInvalidYearQuarterRange = errorer.New("invalid year quarter range")

	errYearQuarterRangeStartFn = errorer.Func(ErrInvalidYearQuarterRange, ErrStart)
	errYearQuarterRangeEndFn   = errorer.Func(ErrInvalidYearQuarterRange, ErrEnd)
	errYearQuarterRangeOrderFn = errorer.Func(ErrInvalidYearQuarterRange, ErrOrder)
	errYearQuarterRangeIdFn    = errorer.Func(ErrInvalidYearQuarterRange, id.ErrInvalid)
)

// YearQuarterRange is the range of YearQuarters from Start to End, inclusive,
// e.g. 2026-Q2 through 2028-Q1.
type YearQuarterRange struct {
	Id    id.ID       `json:"id"`
	Start YearQuarter `json:"start"`
	End   YearQuarter `json:"end"`
}

// Contains reports whether yq is within the range, inclusive of Start and
// End.
func (this YearQuarterRange) Contains(yq YearQuarter) bool {
	return !this.Before(yq) && !this.After(yq)
}

// Before reports whether yq is strictly before Start.
func (this YearQuarterRange) Before(yq YearQuarter) bool {
	return yq.Compare(this.Start) < 0
}

// After reports whether yq is strictly after End.
func (this YearQuarterRange) After(yq YearQuarter) bool {
	return yq.Compare(this.End) > 0
}

// Overlaps reports whether other shares at least one YearQuarter with the
// range. Bounds are inclusive, so ranges that only touch at an endpoint
// overlap.
func (this YearQuarterRange) Overlaps(other YearQuarterRange) bool {
	return !this.Before(other.End) && !this.After(other.Start)
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidYearQuarterRange and the field's sentinel
// (ErrStart, ErrEnd, or ErrOrder). A Start or End failure also wraps
// ErrInvalidYearQuarter.
func (this YearQuarterRange) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errYearQuarterRangeIdFn("%w", err))
	}

	if err := this.Start.Validate(); err != nil {
		errs = append(errs, errYearQuarterRangeStartFn("%w", err))
	}

	if err := this.End.Validate(); err != nil {
		errs = append(errs, errYearQuarterRangeEndFn("%w", err))
	}

	if this.Start.Compare(this.End) > 0 {
		errs = append(errs, errYearQuarterRangeOrderFn("%s > %s", this.Start, this.End))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarterRange) MarshalJSON() ([]byte, error) {
	type alias YearQuarterRange
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearQuarterRange. A JSON null leaves the YearQuarterRange unchanged.
func (this *YearQuarterRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearQuarterRange
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	r := YearQuarterRange(decoded)

	if err := r.Validate(); err != nil {
		return err
	}

	*this = r
	return nil
}

// NewYearQuarterRange returns a validated YearQuarterRange from start to end.
func NewYearQuarterRange(start, end YearQuarter) (YearQuarterRange, error) {
	r := YearQuarterRange{
		Id:    id.New(),
		Start: start,
		End:   end,
	}

	if err := r.Validate(); err != nil {
		return YearQuarterRange{}, err
	}

	return r, nil
}

// MustNewYearQuarterRange is like NewYearQuarterRange but panics if the
// YearQuarterRange is invalid.
func MustNewYearQuarterRange(start, end YearQuarter) YearQuarterRange {
	r, err := NewYearQuarterRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
