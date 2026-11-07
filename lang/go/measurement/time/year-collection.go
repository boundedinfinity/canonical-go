package time

// Source of truth: domain-model/measurement/time/year-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearCollection is wrapped by every YearCollection validation
	// error. The field sentinel ErrYears is shared with Duration.
	ErrInvalidYearCollection = errorer.New("invalid year collection")
	ErrDuplicateYear         = errorer.New("duplicate year")

	errYearCollectionYearsFn     = errorer.Func(ErrInvalidYearCollection, ErrYears)
	errYearCollectionDuplicateFn = errorer.Func(ErrInvalidYearCollection, ErrYears, ErrDuplicateYear)
	errYearCollectionOrderFn     = errorer.Func(ErrInvalidYearCollection, ErrOrder)
	errYearCollectionIdFn        = errorer.Func(ErrInvalidYearCollection, id.ErrInvalid)
)

// YearCollection is a set of years, e.g. the years a festival was held.
// Years are kept in order (earliest first), each at most once.
type YearCollection struct {
	Id    id.ID  `json:"id"`
	Years []Year `json:"years"`
}

// AddYear adds y to Years, keeping order. Adding a year that is already
// present does nothing. It returns an error wrapping ErrInvalidYear if y is
// invalid.
func (this *YearCollection) AddYear(y Year) error {
	if err := y.Validate(); err != nil {
		return err
	}

	if slices.Contains(this.Years, y) {
		return nil
	}

	i := slices.IndexFunc(this.Years, func(other Year) bool { return other > y })

	if i < 0 {
		i = len(this.Years)
	}

	this.Years = slices.Insert(this.Years, i, y)
	return nil
}

// AddRange adds every year from start to end, inclusive. Years do not
// repeat, so the range does not wrap. It returns an error, and adds nothing,
// if either year is invalid, or wrapping ErrInvalidYearCollection and
// ErrOrder if start comes after end.
func (this *YearCollection) AddRange(start, end Year) error {
	if err := start.Validate(); err != nil {
		return err
	}

	if err := end.Validate(); err != nil {
		return err
	}

	if start > end {
		return errYearCollectionOrderFn("%s > %s", start, end)
	}

	for y := start; y <= end; y++ {
		this.AddYear(y)
	}

	return nil
}

// Before reports whether y comes before every year in Years, i.e. before the
// earliest one. It is false when Years is empty or y is invalid.
func (this YearCollection) Before(y Year) bool {
	return y.Validate() == nil && len(this.Years) > 0 && y < slices.Min(this.Years)
}

// After reports whether y comes after every year in Years, i.e. after the
// latest one. It is false when Years is empty or y is invalid.
func (this YearCollection) After(y Year) bool {
	return y.Validate() == nil && len(this.Years) > 0 && y > slices.Max(this.Years)
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidYearCollection and ErrYears. An invalid year
// also wraps ErrInvalidYear, and a repeated year ErrDuplicateYear.
func (this YearCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errYearCollectionIdFn("%w", err))
	}
	seen := map[Year]bool{}

	for _, y := range this.Years {
		if err := y.Validate(); err != nil {
			errs = append(errs, errYearCollectionYearsFn("%w", err))
			continue
		}

		if seen[y] {
			errs = append(errs, errYearCollectionDuplicateFn("%s", y))
		}

		seen[y] = true
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler. An empty YearCollection encodes its
// Years as [] rather than null.
func (this YearCollection) MarshalJSON() ([]byte, error) {
	type alias YearCollection

	if this.Years == nil {
		this.Years = []Year{}
	}

	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearCollection. A JSON null leaves the YearCollection unchanged.
func (this *YearCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	c := YearCollection(decoded)

	if err := c.Validate(); err != nil {
		return err
	}

	*this = c
	return nil
}

// NewYearCollection returns a YearCollection holding years, in order with
// repeats removed. It returns an error wrapping ErrInvalidYear if any year is
// invalid.
func NewYearCollection(years ...Year) (YearCollection, error) {
	c := YearCollection{Id: id.New()}

	for _, y := range years {
		if err := c.AddYear(y); err != nil {
			return YearCollection{}, err
		}
	}

	return c, nil
}

// MustNewYearCollection is like NewYearCollection but panics if any year is
// invalid.
func MustNewYearCollection(years ...Year) YearCollection {
	c, err := NewYearCollection(years...)

	if err != nil {
		panic(err)
	}

	return c
}
