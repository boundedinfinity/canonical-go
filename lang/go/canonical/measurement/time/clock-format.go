package time

// Source of truth: canonical-entities/docs/measurement/time/clock-format.md

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	clockFormatNameValidation      = validation.String[string]("name").OneOf("12-hour", "24-hour")
	clockFormatHourCycleValidation = validation.String[string]("hour-cycle").OneOf("h11", "h12", "h23", "h24")

	// ErrInvalidClockFormat is wrapped by every ClockFormat error.
	ErrInvalidClockFormat   = errorer.New("invalid clock format")
	ErrClockFormatName      = errorer.New("name")
	ErrClockFormatHourCycle = errorer.New("hour-cycle")
	ErrClockFormatMismatch  = errorer.New("12-hour needs h11 or h12, 24-hour needs h23 or h24")
	ErrClockFormatHour      = errorer.New("hour")

	errInvalidClockFormatFn   = errorer.Func(ErrInvalidClockFormat)
	errClockFormatNameFn      = errorer.Func(ErrInvalidClockFormat, ErrClockFormatName)
	errClockFormatHourCycleFn = errorer.Func(ErrInvalidClockFormat, ErrClockFormatHourCycle)
	errClockFormatMismatchFn  = errorer.Func(ErrInvalidClockFormat, ErrClockFormatMismatch)
	errClockFormatHourFn      = errorer.Func(ErrInvalidClockFormat, ErrClockFormatHour)
)

// ClockFormat is the way the hours of a day are counted and written on a
// clock, such as the 12-hour clock with AM and PM or the 24-hour clock.
type ClockFormat struct {
	Name      string `json:"name"`
	HourCycle string `json:"hour-cycle"`
}

// Validate checks every field and returns all failures joined together.
func (this ClockFormat) Validate() error {
	var errs []error

	if err := clockFormatNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errClockFormatNameFn("%w", err))
	}

	if err := clockFormatHourCycleValidation.Validate(this.HourCycle); err != nil {
		errs = append(errs, errClockFormatHourCycleFn("%w", err))
	}

	twelveHour := this.HourCycle == "h11" || this.HourCycle == "h12"

	if this.Name == "12-hour" && !twelveHour {
		errs = append(errs, errClockFormatMismatchFn("12-hour goes with h11 or h12, not %q", this.HourCycle))
	}

	if this.Name == "24-hour" && (this.HourCycle == "h11" || this.HourCycle == "h12") {
		errs = append(errs, errClockFormatMismatchFn("24-hour goes with h23 or h24, not %q", this.HourCycle))
	}

	return errorer.Join(errs...)
}

// FormatHour writes the hour as this format shows it, e.g. 13 -> "1 PM" with
// h12 or "13" with h23.
func (this ClockFormat) FormatHour(h HourOfDay) (string, error) {
	if err := this.Validate(); err != nil {
		return "", err
	}

	if err := h.Validate(); err != nil {
		return "", errClockFormatHourFn("%w", err)
	}

	hour := h.Hour

	switch this.HourCycle {
	case "h11":
		return fmt.Sprintf("%d %s", hour%12, clockFormatSuffix(hour)), nil
	case "h12":
		number := hour % 12

		if number == 0 {
			number = 12
		}

		return fmt.Sprintf("%d %s", number, clockFormatSuffix(hour)), nil
	case "h24":
		if hour == 0 {
			return "24", nil
		}

		return fmt.Sprintf("%02d", hour), nil
	default:
		return fmt.Sprintf("%02d", hour), nil
	}
}

// ParseHour reads an hour written in this format back to 0-23, e.g. "12 AM" ->
// 0 and "1 PM" -> 13.
func (this ClockFormat) ParseHour(s string) (HourOfDay, error) {
	if err := this.Validate(); err != nil {
		return HourOfDay{}, err
	}

	switch this.HourCycle {
	case "h11", "h12":
		return this.parseHour12(s)
	case "h24":
		number, err := strconv.Atoi(strings.TrimSpace(s))

		if err != nil || number < 1 || number > 24 {
			return HourOfDay{}, errClockFormatHourFn("%q is not an hour in %q", s, this.HourCycle)
		}

		if number == 24 {
			number = 0
		}

		return HourOfDay{Hour: number}, nil
	default:
		number, err := strconv.Atoi(strings.TrimSpace(s))

		if err != nil || number < 0 || number > 23 {
			return HourOfDay{}, errClockFormatHourFn("%q is not an hour in %q", s, this.HourCycle)
		}

		return HourOfDay{Hour: number}, nil
	}
}

func (this ClockFormat) parseHour12(s string) (HourOfDay, error) {
	fields := strings.Fields(strings.ToUpper(s))

	if len(fields) != 2 || (fields[1] != "AM" && fields[1] != "PM") {
		return HourOfDay{}, errClockFormatHourFn("%q is not an hour in %q", s, this.HourCycle)
	}

	number, err := strconv.Atoi(fields[0])

	if err != nil {
		return HourOfDay{}, errClockFormatHourFn("%q is not an hour in %q", s, this.HourCycle)
	}

	minimum := 0
	maximum := 11

	if this.HourCycle == "h12" {
		minimum = 1
		maximum = 12
	}

	if number < minimum || number > maximum {
		return HourOfDay{}, errClockFormatHourFn("%d is not an hour in %q", number, this.HourCycle)
	}

	if this.HourCycle == "h11" {
		if fields[1] == "PM" {
			number += 12
		}

		return HourOfDay{Hour: number}, nil
	}

	number = number % 12

	if fields[1] == "PM" {
		number += 12
	}

	return HourOfDay{Hour: number}, nil
}

// MarshalJSON implements json.Marshaler.
func (this ClockFormat) MarshalJSON() ([]byte, error) {
	type alias ClockFormat
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *ClockFormat) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ClockFormat
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidClockFormatFn("%w", err)
	}

	format := ClockFormat(decoded)

	if err := format.Validate(); err != nil {
		return err
	}

	*this = format
	return nil
}

// NewClockFormat returns a validated ClockFormat.
func NewClockFormat(name, hourCycle string) (ClockFormat, error) {
	format := ClockFormat{Name: name, HourCycle: hourCycle}

	if err := format.Validate(); err != nil {
		return ClockFormat{}, err
	}

	return format, nil
}

// MustNewClockFormat is like NewClockFormat but panics if it is invalid.
func MustNewClockFormat(name, hourCycle string) ClockFormat {
	format, err := NewClockFormat(name, hourCycle)

	if err != nil {
		panic(err)
	}

	return format
}

func clockFormatSuffix(hour int) string {
	if hour < 12 {
		return "AM"
	}

	return "PM"
}
