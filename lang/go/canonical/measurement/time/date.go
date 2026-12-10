// Package time implements the models in canonical-entities/docs/measurement/time.
//
// Source of truth: canonical-entities/docs/measurement/time/date.md
package time

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// datePattern is the spec's validation rule for Date.
	datePattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])$`)

	// dateOffsetPattern is the UTC offset accepted by Today, e.g. Z or -05:00.
	dateOffsetPattern = regexp.MustCompile(`^(Z|z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

	// ErrInvalidDate is wrapped by every Date error.
	ErrInvalidDate = errorer.New("invalid date")

	// ErrDate is the field sentinel for a Date field in the other models of
	// this package. CategorizedDate also wraps it.
	ErrDate = errorer.New("date")

	// ErrName is the field sentinel for a Name field. DateCategory also wraps
	// it.
	ErrName = errorer.New("name")

	errDateFn = errorer.Func(ErrInvalidDate)
)

// ZeroDate is the zero value. It is not a valid Date.
var ZeroDate = Date{}

// Date is a calendar day with no time of day and no time zone, written as an
// RFC 3339 full-date, e.g. 1990-07-14.
//
// It is stored at midnight UTC. It serializes as a string.
type Date time.Time

// Time returns the date as a time.Time at midnight UTC.
func (this Date) Time() time.Time {
	return time.Time(this)
}

// String returns the RFC 3339 full-date representation.
func (this Date) String() string {
	return time.Time(this).Format(time.DateOnly)
}

// IsZero reports whether the Date is the zero value.
func (this Date) IsZero() bool {
	return time.Time(this).IsZero()
}

// Compare returns -1, 0 or 1 as this Date is before, the same as or after
// other.
func (this Date) Compare(other Date) int {
	return time.Time(this).Compare(time.Time(other))
}

// Validate returns an error wrapping ErrInvalidDate if the Date is the zero
// value.
func (this Date) Validate() error {
	if this.IsZero() {
		return errDateFn("must not be zero")
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (this Date) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Date) UnmarshalText(b []byte) error {
	d, err := ParseDate(string(b))

	if err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this Date) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *Date) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errDateFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Today returns the current calendar day at the given UTC offset, e.g. Z or
// -05:00. It returns an error wrapping ErrInvalidDate if the offset is invalid.
func Today(offset string) (Date, error) {
	loc, err := dateOffsetLocation(offset)

	if err != nil {
		return ZeroDate, errDateFn("%w", err)
	}

	now := time.Now().In(loc)

	return Date(time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)), nil
}

// ParseDate returns the Date written in s. It returns an error wrapping
// ErrInvalidDate if s is not an RFC 3339 full-date or the day doesn't exist in
// the given month and year.
func ParseDate(s string) (Date, error) {
	if !datePattern.MatchString(s) {
		return ZeroDate, errDateFn("%q is not an RFC 3339 full-date", s)
	}

	t, err := time.Parse(time.DateOnly, s)

	if err != nil {
		return ZeroDate, errDateFn("%q: %w", s, err)
	}

	return Date(t), nil
}

// MustParseDate is like ParseDate but panics on error.
func MustParseDate(s string) Date {
	d, err := ParseDate(s)

	if err != nil {
		panic(err)
	}

	return d
}

// dateOffsetLocation reads a UTC offset as a fixed zone.
func dateOffsetLocation(offset string) (*time.Location, error) {
	if !dateOffsetPattern.MatchString(offset) {
		return nil, fmt.Errorf("%q is not a UTC offset", offset)
	}

	if strings.EqualFold(offset, "Z") {
		return time.UTC, nil
	}

	sign := 1

	if offset[0] == '-' {
		sign = -1
	}

	hours, _ := strconv.Atoi(offset[1:3])
	minutes, _ := strconv.Atoi(offset[4:6])

	return time.FixedZone(offset, sign*(hours*3600+minutes*60)), nil
}
