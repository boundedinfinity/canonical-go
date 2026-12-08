package time

// Source of truth: canonical-entities/docs/measurement/time/hour-of-day.md

import (
	"encoding/json"
	"strconv"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	hourOfDayValidation = validation.Integer[int]("hour").Min(0).Max(23)

	// ErrInvalidHourOfDay is wrapped by every HourOfDay error.
	ErrInvalidHourOfDay = errorer.New("invalid hour of day")
	ErrHourOfDayHour    = errorer.New("hour")

	errInvalidHourOfDayFn = errorer.Func(ErrInvalidHourOfDay)
	errHourOfDayHourFn    = errorer.Func(ErrInvalidHourOfDay, ErrHourOfDayHour)
)

// HourOfDay is a single hour of the day, counted from midnight, 0 through 23,
// with no date and no offset from UTC.
//
// The spec declares no written form, so it serializes as a JSON object.
type HourOfDay struct {
	Hour int `json:"hour"`
}

// Number returns the hour, 0 through 23.
func (this HourOfDay) Number() int {
	return this.Hour
}

// String returns the decimal hour, e.g. 9.
func (this HourOfDay) String() string {
	return strconv.Itoa(this.Hour)
}

// Validate returns an error wrapping ErrInvalidHourOfDay unless Hour is 0
// through 23.
func (this HourOfDay) Validate() error {
	var errs []error

	if err := hourOfDayValidation.Validate(this.Hour); err != nil {
		errs = append(errs, errHourOfDayHourFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this HourOfDay) MarshalJSON() ([]byte, error) {
	type alias HourOfDay
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HourOfDay) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HourOfDay
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHourOfDayFn("%w", err)
	}

	hour := HourOfDay(decoded)

	if err := hour.Validate(); err != nil {
		return err
	}

	*this = hour
	return nil
}

// NewHourOfDay returns a validated HourOfDay for the given hour.
func NewHourOfDay(hour int) (HourOfDay, error) {
	h := HourOfDay{Hour: hour}

	if err := h.Validate(); err != nil {
		return HourOfDay{}, err
	}

	return h, nil
}

// MustNewHourOfDay is like NewHourOfDay but panics if the hour is invalid.
func MustNewHourOfDay(hour int) HourOfDay {
	h, err := NewHourOfDay(hour)

	if err != nil {
		panic(err)
	}

	return h
}
