package time

// Source of truth: canonical-entities/docs/measurement/time/year.md

import (
	"encoding/json"
	"regexp"
	"strconv"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// yearPattern is the spec's text validation rule.
	yearPattern = regexp.MustCompile(`^-?(0|[1-9][0-9]*)$`)

	// ErrInvalidYear is wrapped by every Year error.
	ErrInvalidYear = errorer.New("invalid year")

	errYearFn = errorer.Func(ErrInvalidYear)
)

// ZeroYear is the zero value, year 0 (1 BC). It is a valid Year.
var ZeroYear = Year{Year: 0}

// Year is a year of the Gregorian calendar with no month or day, numbered as
// ISO 8601 numbers years: year 0 is 1 BC and negative years are earlier still.
//
// It serializes as a JSON number; the text form is the decimal year.
type Year struct {
	Year int `json:"year"`
}

// Number returns the year number.
func (this Year) Number() int {
	return this.Year
}

// String returns the decimal year, e.g. 2026 or -2999.
func (this Year) String() string {
	return strconv.Itoa(this.Year)
}

// IsLeap reports whether the year is a leap year in the proleptic Gregorian
// calendar. Year 0 is a leap year.
func (this Year) IsLeap() bool {
	return this.Year%4 == 0 && (this.Year%100 != 0 || this.Year%400 == 0)
}

// Compare returns -1, 0 or 1 as this Year is before, the same as or after
// other.
func (this Year) Compare(other Year) int {
	switch {
	case this.Year < other.Year:
		return -1
	case this.Year > other.Year:
		return 1
	default:
		return 0
	}
}

// Validate returns nil: every whole number is a year.
func (this Year) Validate() error {
	return nil
}

// MarshalText implements encoding.TextMarshaler.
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
	return json.Marshal(this.Year)
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON number and
// leaves the receiver unchanged on error or JSON null.
func (this *Year) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var number int

	if err := json.Unmarshal(data, &number); err != nil {
		return errYearFn("%w", err)
	}

	*this = Year{Year: number}
	return nil
}

// ParseYear returns the Year written in s: the decimal year with a leading -
// for negative years and no leading zeros.
func ParseYear(s string) (Year, error) {
	if !yearPattern.MatchString(s) {
		return ZeroYear, errYearFn("%q is not a year", s)
	}

	number, err := strconv.Atoi(s)

	if err != nil {
		return ZeroYear, errYearFn("%q: %w", s, err)
	}

	return Year{Year: number}, nil
}

// MustParseYear is like ParseYear but panics on error.
func MustParseYear(s string) Year {
	y, err := ParseYear(s)

	if err != nil {
		panic(err)
	}

	return y
}

// NewYear returns a Year for the given number.
func NewYear(number int) Year {
	return Year{Year: number}
}
