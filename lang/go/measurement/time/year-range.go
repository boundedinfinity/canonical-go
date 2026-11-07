package time

// Source of truth: domain-model/measurement/time/year-range.md

import (
	"encoding/json"

	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidYearRange is wrapped by every YearRange validation error.
	// The field sentinels (ErrStart, ErrEnd, ErrOrder) are shared with
	// DateTimeRange.
	ErrInvalidYearRange = errorer.New("invalid year range")

	errYearRangeStartFn = errorer.Func(ErrInvalidYearRange, ErrStart)
	errYearRangeEndFn   = errorer.Func(ErrInvalidYearRange, ErrEnd)
	errYearRangeOrderFn = errorer.Func(ErrInvalidYearRange, ErrOrder)
)

// YearRange is the range of Years from Start to End, inclusive. Either end
// may be missing: no Start extends into the past without limit, and no End
// is ongoing.
type YearRange struct {
	Start optioner.Option[Year] `json:"start,omitzero"`
	End   optioner.Option[Year] `json:"end,omitzero"`
}

// Contains reports whether y is within the range, inclusive of Start and End.
func (this YearRange) Contains(y Year) bool {
	return !this.Before(y) && !this.After(y)
}

// Before reports whether y is strictly before Start. It is always false when
// there is no Start.
func (this YearRange) Before(y Year) bool {
	return this.Start.Defined() && y < this.Start.Get()
}

// After reports whether y is strictly after End. It is always false when
// there is no End.
func (this YearRange) After(y Year) bool {
	return this.End.Defined() && y > this.End.Get()
}

// Overlaps reports whether other shares at least one Year with the range.
// Bounds are inclusive, so ranges that only touch at an endpoint overlap, and
// a missing end extends without limit.
func (this YearRange) Overlaps(other YearRange) bool {
	startsBeforeOtherEnds := !other.End.Defined() || !this.Before(other.End.Get())
	endsAfterOtherStarts := !other.Start.Defined() || !this.After(other.Start.Get())

	return startsBeforeOtherEnds && endsAfterOtherStarts
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidYearRange and the field's sentinel (ErrStart,
// ErrEnd, or ErrOrder). A Year is always valid, so in practice only ErrOrder
// can occur.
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

	if this.Start.Defined() && this.End.Defined() && this.Start.Get() > this.End.Get() {
		errs = append(errs, errYearRangeOrderFn("%s > %s", this.Start.Get(), this.End.Get()))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this YearRange) MarshalJSON() ([]byte, error) {
	type alias YearRange
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearRange. A JSON null leaves the YearRange unchanged.
func (this *YearRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearRange
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	r := YearRange(decoded)

	if err := r.Validate(); err != nil {
		return err
	}

	*this = r
	return nil
}

// NewYearRange returns a validated YearRange. Pass optioner.None for a
// missing end, e.g. NewYearRange(optioner.Some(Year(1900)), optioner.None[Year]())
// for a range that is ongoing.
func NewYearRange(start, end optioner.Option[Year]) (YearRange, error) {
	r := YearRange{
		Start: start,
		End:   end,
	}

	if err := r.Validate(); err != nil {
		return YearRange{}, err
	}

	return r, nil
}

// MustNewYearRange is like NewYearRange but panics if the YearRange is
// invalid.
func MustNewYearRange(start, end optioner.Option[Year]) YearRange {
	r, err := NewYearRange(start, end)

	if err != nil {
		panic(err)
	}

	return r
}
