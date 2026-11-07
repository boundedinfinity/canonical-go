package time

// Source of truth: domain-model/measurement/time/year.md

import (
	"encoding/json"
	"regexp"
	"strconv"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
)

// ErrInvalidYear is returned when a value is not a valid year.
var ErrInvalidYear = errorer.New("invalid year")
var errInvalidYearFn = errorer.Func(ErrInvalidYear)

var yearText = regexp.MustCompile(`^-?[0-9]+$`)

// ZeroYear is the zero value, year 0 (1 BC). It is a valid Year.
var ZeroYear = Year(0)

// Year is a year of the Gregorian calendar with no month or day, numbered by
// ISO 8601: year 0 is 1 BC, and year -n is n + 1 BC.
//
// It serializes as a JSON number, e.g. -1200.
type Year int

// Number returns the year number.
func (this Year) Number() int {
	return int(this)
}

// IsLeap reports whether the year is a leap year in the proleptic Gregorian
// calendar. Year 0 is a leap year.
func (this Year) IsLeap() bool {
	if this%400 == 0 {
		return true
	}

	if this%100 == 0 {
		return false
	}

	return this%4 == 0
}

// String returns the decimal year, e.g. "2026" or "-1200".
func (this Year) String() string {
	return strconv.Itoa(int(this))
}

// IsZero reports whether the Year is the zero value, year 0.
func (this Year) IsZero() bool {
	return this == ZeroYear
}

// Validate always returns nil: every Year, including year 0, is valid.
func (this Year) Validate() error {
	return nil
}

// MarshalText implements encoding.TextMarshaler, so the Year can be a map key.
func (this Year) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Year) UnmarshalText(b []byte) error {
	y, err := ParseYear(string(b))

	if err != nil {
		return err
	}

	*this = y
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Year as a JSON number.
func (this Year) MarshalJSON() ([]byte, error) {
	return json.Marshal(int(this))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON integer.
// A JSON null leaves the Year unchanged.
func (this *Year) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var n int

	if err := json.Unmarshal(data, &n); err != nil {
		return errInvalidYearFn("%w", err)
	}

	*this = Year(n)
	return nil
}

// NewYear returns the year of t, in t's own location.
func NewYear(t time.Time) Year {
	return Year(t.Year())
}

// ParseYear returns the Year represented by s, a decimal year with an
// optional leading "-" ("2026", "-1200").
// It returns an error wrapping ErrInvalidYear for anything else.
func ParseYear(s string) (Year, error) {
	if !yearText.MatchString(s) {
		return ZeroYear, errInvalidYearFn("%q", s)
	}

	n, err := strconv.Atoi(s)

	if err != nil {
		return ZeroYear, errInvalidYearFn("%q: %w", s, err)
	}

	return Year(n), nil
}

// MustParseYear is like ParseYear but panics if s is not a valid year.
func MustParseYear(s string) Year {
	y, err := ParseYear(s)

	if err != nil {
		panic(err)
	}

	return y
}
