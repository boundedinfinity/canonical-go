package time

// Source of truth: domain-model/measurement/time/hour-of-day-collection.md

import (
	"encoding/json"
	"slices"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidHourOfDayCollection is wrapped by every HourOfDayCollection
	// validation error. The field sentinel ErrHours is shared with Duration.
	ErrInvalidHourOfDayCollection = errorer.New("invalid hour of day collection")
	ErrDuplicateHour              = errorer.New("duplicate hour")

	errHourOfDayCollectionHoursFn     = errorer.Func(ErrInvalidHourOfDayCollection, ErrHours)
	errHourOfDayCollectionDuplicateFn = errorer.Func(ErrInvalidHourOfDayCollection, ErrHours, ErrDuplicateHour)
	errHourOfDayCollectionIdFn        = errorer.Func(ErrInvalidHourOfDayCollection, id.ErrInvalid)
)

// HourOfDayCollection is a set of hours of the day, e.g. the hours a service is
// staffed. Hours are kept in order (0 first), each at most once.
type HourOfDayCollection struct {
	Id    id.ID       `json:"id"`
	Hours []HourOfDay `json:"hours"`
}

// AddHour adds h to Hours, keeping order. Adding an hour that is already
// present does nothing. It returns an error wrapping ErrInvalidHourOfDay if h
// is invalid.
func (this *HourOfDayCollection) AddHour(h HourOfDay) error {
	if err := h.Validate(); err != nil {
		return err
	}

	if slices.Contains(this.Hours, h) {
		return nil
	}

	i := slices.IndexFunc(this.Hours, func(other HourOfDay) bool { return other > h })

	if i < 0 {
		i = len(this.Hours)
	}

	this.Hours = slices.Insert(this.Hours, i, h)
	return nil
}

// AddRange adds every hour from start to end, inclusive. If start comes after
// end, the range wraps past midnight: 22 to 1 adds 22, 23, 0, and 1. It
// returns an error wrapping ErrInvalidHourOfDay, and adds nothing, if either
// hour is invalid.
func (this *HourOfDayCollection) AddRange(start, end HourOfDay) error {
	if err := start.Validate(); err != nil {
		return err
	}

	if err := end.Validate(); err != nil {
		return err
	}

	for h := start; ; h = (h + 1) % 24 {
		this.AddHour(h)

		if h == end {
			return nil
		}
	}
}

// Before reports whether h comes before every hour in Hours, i.e. before the
// earliest one. It is false when Hours is empty or h is invalid.
func (this HourOfDayCollection) Before(h HourOfDay) bool {
	return h.Validate() == nil && len(this.Hours) > 0 && h < slices.Min(this.Hours)
}

// After reports whether h comes after every hour in Hours, i.e. after the
// latest one. It is false when Hours is empty or h is invalid.
func (this HourOfDayCollection) After(h HourOfDay) bool {
	return h.Validate() == nil && len(this.Hours) > 0 && h > slices.Max(this.Hours)
}

// Validate checks every field and returns all failures joined together.
// An invalid Id wraps ErrId.
// Each failure wraps ErrInvalidHourOfDayCollection and ErrHours. An invalid
// hour also wraps ErrInvalidHourOfDay, and a repeated hour ErrDuplicateHour.
func (this HourOfDayCollection) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHourOfDayCollectionIdFn("%w", err))
	}
	var seen [24]bool

	for _, h := range this.Hours {
		if err := h.Validate(); err != nil {
			errs = append(errs, errHourOfDayCollectionHoursFn("%w", err))
			continue
		}

		if seen[h] {
			errs = append(errs, errHourOfDayCollectionDuplicateFn("%s", h))
		}

		seen[h] = true
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler. An empty HourOfDayCollection encodes
// its Hours as [] rather than null.
func (this HourOfDayCollection) MarshalJSON() ([]byte, error) {
	type alias HourOfDayCollection

	if this.Hours == nil {
		this.Hours = []HourOfDay{}
	}

	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// HourOfDayCollection. A JSON null leaves the HourOfDayCollection unchanged.
func (this *HourOfDayCollection) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDayCollection
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	c := HourOfDayCollection(decoded)

	if err := c.Validate(); err != nil {
		return err
	}

	*this = c
	return nil
}

// NewHourOfDayCollection returns an HourOfDayCollection holding hours, in
// order with repeats removed. It returns an error wrapping
// ErrInvalidHourOfDay if any hour is invalid.
func NewHourOfDayCollection(hours ...HourOfDay) (HourOfDayCollection, error) {
	c := HourOfDayCollection{Id: id.New()}

	for _, h := range hours {
		if err := c.AddHour(h); err != nil {
			return HourOfDayCollection{}, err
		}
	}

	return c, nil
}

// MustNewHourOfDayCollection is like NewHourOfDayCollection but panics if any
// hour is invalid.
func MustNewHourOfDayCollection(hours ...HourOfDay) HourOfDayCollection {
	c, err := NewHourOfDayCollection(hours...)

	if err != nil {
		panic(err)
	}

	return c
}
