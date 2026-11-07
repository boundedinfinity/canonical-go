package time

// Source of truth: domain-model/measurement/time/year-quarter-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearQuarterCollection is wrapped by every
	// YearQuarterCollection validation error.
	ErrInvalidYearQuarterCollection = errorer.New("invalid year quarter collection")
	ErrYearQuarters                 = errorer.New("year-quarters")
	ErrDuplicateYearQuarter         = errorer.New("duplicate year quarter")

	errYearQuarterCollectionYearQuartersFn = errorer.Func(ErrInvalidYearQuarterCollection, ErrYearQuarters)
	errYearQuarterCollectionDuplicateFn    = errorer.Func(ErrInvalidYearQuarterCollection, ErrYearQuarters, ErrDuplicateYearQuarter)
	errYearQuarterCollectionOrderFn        = errorer.Func(ErrInvalidYearQuarterCollection, ErrOrder)
	errYearQuarterCollectionIdFn           = errorer.Func(ErrInvalidYearQuarterCollection, id.ErrInvalid)
)

// YearQuarterCollection is a set of quarters of specific years, e.g. the
// quarters a project was funded. YearQuarters are kept in order (earliest
// first), each at most once.
type YearQuarterCollection struct {
	Id           id.ID         `json:"id"`
	YearQuarters []YearQuarter `json:"year-quarters"`
}

// AddYearQuarter adds yq to YearQuarters, keeping order. Adding a year
// quarter that is already present does nothing. It returns an error wrapping
// ErrInvalidYearQuarter if yq is invalid.
func (this *YearQuarterCollection) AddYearQuarter(yq YearQuarter) error {
	if err := yq.Validate(); err != nil {
		return err
	}

	if slices.Contains(this.YearQuarters, yq) {
		return nil
	}

	i := slices.IndexFunc(this.YearQuarters, func(other YearQuarter) bool { return other.Compare(yq) > 0 })

	if i < 0 {
		i = len(this.YearQuarters)
	}

	this.YearQuarters = slices.Insert(this.YearQuarters, i, yq)
	return nil
}

// AddRange adds every year quarter from start to end, inclusive. After Q4
// comes Q1 of the next year. Year quarters do not repeat, so the range does
// not wrap. It returns an error, and adds nothing, if either year quarter is
// invalid, or wrapping ErrInvalidYearQuarterCollection and ErrOrder if start
// comes after end.
func (this *YearQuarterCollection) AddRange(start, end YearQuarter) error {
	if err := start.Validate(); err != nil {
		return err
	}

	if err := end.Validate(); err != nil {
		return err
	}

	if start.Compare(end) > 0 {
		return errYearQuarterCollectionOrderFn("%s > %s", start, end)
	}

	for yq := start; yq.Compare(end) <= 0; {
		this.AddYearQuarter(yq)

		if yq.Quarter == Q4 {
			yq = YearQuarter{Year: yq.Year + 1, Quarter: Q1}
		} else {
			yq.Quarter++
		}
	}

	return nil
}

// Before reports whether yq comes before every year quarter in
// YearQuarters, i.e. before the earliest one. It is false when YearQuarters
// is empty or yq is invalid.
func (this YearQuarterCollection) Before(yq YearQuarter) bool {
	return yq.Validate() == nil && len(this.YearQuarters) > 0 && yq.Compare(slices.MinFunc(this.YearQuarters, YearQuarter.Compare)) < 0
}

// After reports whether yq comes after every year quarter in YearQuarters,
// i.e. after the latest one. It is false when YearQuarters is empty or yq is
// invalid.
func (this YearQuarterCollection) After(yq YearQuarter) bool {
	return yq.Validate() == nil && len(this.YearQuarters) > 0 && yq.Compare(slices.MaxFunc(this.YearQuarters, YearQuarter.Compare)) > 0
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidYearQuarterCollection and ErrYearQuarters. An
// invalid year quarter also wraps ErrInvalidYearQuarter, and a repeated year
// quarter ErrDuplicateYearQuarter.
func (this YearQuarterCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errYearQuarterCollectionIdFn("%w", err))
	}
	seen := map[YearQuarter]bool{}

	for _, yq := range this.YearQuarters {
		if err := yq.Validate(); err != nil {
			errs = append(errs, errYearQuarterCollectionYearQuartersFn("%w", err))
			continue
		}

		if seen[yq] {
			errs = append(errs, errYearQuarterCollectionDuplicateFn("%s", yq))
		}

		seen[yq] = true
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler. An empty YearQuarterCollection
// encodes its YearQuarters as [] rather than null.
func (this YearQuarterCollection) MarshalJSON() ([]byte, error) {
	type alias YearQuarterCollection

	if this.YearQuarters == nil {
		this.YearQuarters = []YearQuarter{}
	}

	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// YearQuarterCollection. A JSON null leaves the YearQuarterCollection
// unchanged.
func (this *YearQuarterCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias YearQuarterCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	c := YearQuarterCollection(decoded)

	if err := c.Validate(); err != nil {
		return err
	}

	*this = c
	return nil
}

// NewYearQuarterCollection returns a YearQuarterCollection holding
// yearQuarters, in order with repeats removed. It returns an error wrapping
// ErrInvalidYearQuarter if any year quarter is invalid.
func NewYearQuarterCollection(yearQuarters ...YearQuarter) (YearQuarterCollection, error) {
	c := YearQuarterCollection{Id: id.New()}

	for _, yq := range yearQuarters {
		if err := c.AddYearQuarter(yq); err != nil {
			return YearQuarterCollection{}, err
		}
	}

	return c, nil
}

// MustNewYearQuarterCollection is like NewYearQuarterCollection but panics if
// any year quarter is invalid.
func MustNewYearQuarterCollection(yearQuarters ...YearQuarter) YearQuarterCollection {
	c, err := NewYearQuarterCollection(yearQuarters...)

	if err != nil {
		panic(err)
	}

	return c
}
