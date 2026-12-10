package time

// Source of truth: canonical-entities/docs/measurement/time/date-time.md

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// dateTimePattern is the spec's validation rule.
	dateTimePattern = regexp.MustCompile(`^[0-9]{4}-(0[1-9]|1[0-2])-(0[1-9]|[12][0-9]|3[01])[Tt ]([01][0-9]|2[0-3]):[0-5][0-9]:([0-5][0-9]|60)(\.[0-9]{1,9})?(Z|z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

	// ErrInvalidDateTime is wrapped by every DateTime error.
	ErrInvalidDateTime = errorer.New("invalid date time")

	errDateTimeFn = errorer.Func(ErrInvalidDateTime)
)

// ZeroDateTime is the zero value. It is not a valid DateTime.
var ZeroDateTime = DateTime{}

// DateTime is an exact moment, as a date and a time of day with its offset
// from UTC, written as in RFC 3339, e.g. 2026-12-02T14:30:00Z.
type DateTime time.Time

// Time returns the moment as a time.Time.
func (this DateTime) Time() time.Time {
	return time.Time(this)
}

// String returns the RFC 3339 representation, with an uppercase T and Z and
// fractional seconds only when present.
func (this DateTime) String() string {
	return time.Time(this).Format(time.RFC3339Nano)
}

// IsZero reports whether the DateTime is the zero value.
func (this DateTime) IsZero() bool {
	return time.Time(this).IsZero()
}

// Equal reports whether this and other are the same moment, even when their
// offsets differ.
func (this DateTime) Equal(other DateTime) bool {
	return time.Time(this).Equal(time.Time(other))
}

// Compare returns -1, 0 or 1 as this DateTime is before, the same moment as or
// after other.
func (this DateTime) Compare(other DateTime) int {
	return time.Time(this).Compare(time.Time(other))
}

// Validate returns an error wrapping ErrInvalidDateTime if the DateTime is the
// zero value.
func (this DateTime) Validate() error {
	if this.IsZero() {
		return errDateTimeFn("must not be zero")
	}

	return nil
}

// Date returns the calendar day as written, in the value's own offset.
func (this DateTime) Date() Date {
	t := time.Time(this)

	return Date(time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, time.UTC))
}

// Add returns the moment the duration after this one, keeping this value's
// offset. Years and months are added on the calendar first, then weeks and
// days, then hours, minutes and seconds.
func (this DateTime) Add(d Duration) (DateTime, error) {
	if err := d.Validate(); err != nil {
		return ZeroDateTime, err
	}

	parts := d.parts()
	t := time.Time(this)
	t = addDateTimeMonths(t, parts.years*12+parts.months)
	t = t.AddDate(0, 0, parts.days+7*parts.weeks)
	t = t.Add(time.Duration(parts.hours)*time.Hour +
		time.Duration(parts.minutes)*time.Minute +
		time.Duration(parts.seconds)*time.Second)

	return DateTime(t), nil
}

// addDateTimeMonths adds whole months on the calendar, using the month's last
// day when the day doesn't exist in the resulting month.
func addDateTimeMonths(t time.Time, months int) time.Time {
	first := time.Date(t.Year(), t.Month()+time.Month(months), 1, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	last := time.Date(first.Year(), first.Month()+1, 0, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())

	day := t.Day()

	if day > last.Day() {
		day = last.Day()
	}

	return time.Date(first.Year(), first.Month(), day, t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
}

// MarshalText implements encoding.TextMarshaler.
func (this DateTime) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *DateTime) UnmarshalText(b []byte) error {
	d, err := ParseDateTime(string(b))

	if err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this DateTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *DateTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errDateTimeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Now returns the current moment in UTC.
func Now() DateTime {
	return DateTime(time.Now().UTC())
}

// ParseDateTime returns the DateTime written in s. It accepts t or a space as
// the separator and a lowercase z, and reads a leap second as 59.
func ParseDateTime(s string) (DateTime, error) {
	if !dateTimePattern.MatchString(s) {
		return ZeroDateTime, errDateTimeFn("%q is not an RFC 3339 date-time", s)
	}

	normalized := s[:10] + "T" + s[11:]
	normalized = strings.ReplaceAll(normalized, "z", "Z")

	parsed, err := time.Parse(time.RFC3339Nano, normalized)

	if err != nil {
		parsed, err = time.Parse(time.RFC3339Nano, strings.Replace(normalized, ":60", ":59", 1))
	}

	if err != nil {
		return ZeroDateTime, errDateTimeFn("%q: %w", s, err)
	}

	return DateTime(parsed), nil
}

// MustParseDateTime is like ParseDateTime but panics on error.
func MustParseDateTime(s string) DateTime {
	d, err := ParseDateTime(s)

	if err != nil {
		panic(err)
	}

	return d
}
