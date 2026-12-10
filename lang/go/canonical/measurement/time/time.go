package time

// Source of truth: canonical-entities/docs/measurement/time/time.md

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
)

const (
	timeParseLayout   = "15:04:05.999999999Z07:00"
	timeFormatLayout  = "15:04:05.999999999Z07:00"
	timePartialLayout = "15:04:05.999999999"
)

var (
	// timePattern is the spec's validation rule.
	timePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]:([0-5][0-9]|60)(\.[0-9]{1,9})?(Z|z|[+-]([01][0-9]|2[0-3]):[0-5][0-9])$`)

	// ErrInvalidTime is wrapped by every Time error.
	ErrInvalidTime = errorer.New("invalid time")

	errTimeFn = errorer.Func(ErrInvalidTime)
)

// ZeroTime is the zero value, midnight UTC ("00:00:00Z"). It is a valid Time.
var ZeroTime = Time{}

// Time is a time of day with its offset from UTC and no date, written as an
// RFC 3339 full-time, e.g. 14:30:00-05:00.
//
// It is stored on 0001-01-01 in its own offset, so the zero value is midnight
// UTC.
type Time time.Time

// Time returns the time of day on 0001-01-01, in its own offset.
func (this Time) Time() time.Time {
	return time.Time(this)
}

// String returns the RFC 3339 full-time representation, with an uppercase Z
// for UTC and fractional seconds only when present.
func (this Time) String() string {
	return time.Time(this).Format(timeFormatLayout)
}

// IsZero reports whether the Time is the zero value.
func (this Time) IsZero() bool {
	return time.Time(this).IsZero()
}

// Validate returns an error wrapping ErrInvalidTime unless the value holds a
// valid time of day.
func (this Time) Validate() error {
	t := time.Time(this)

	if t.Hour() < 0 || t.Hour() > 23 || t.Minute() < 0 || t.Minute() > 59 || t.Second() < 0 || t.Second() > 60 {
		return errTimeFn("must be a time of day")
	}

	return nil
}

// PartialTime returns the time of day without its offset.
func (this Time) PartialTime() PartialTime {
	return PartialTime(time.Time(this).Format(timePartialLayout))
}

// instant returns the time as an instant on its day, so times with different
// offsets compare by what they mean rather than by their digits.
func (this Time) instant() time.Time {
	return time.Time(this).UTC()
}

// MarshalText implements encoding.TextMarshaler.
func (this Time) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Time) UnmarshalText(b []byte) error {
	t, err := ParseTime(string(b))

	if err != nil {
		return err
	}

	*this = t
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this Time) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *Time) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errTimeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseTime returns the Time written in s. The z offset and a leap second are
// accepted; the leap second is read as 59.
func ParseTime(s string) (Time, error) {
	if !timePattern.MatchString(s) {
		return ZeroTime, errTimeFn("%q is not an RFC 3339 full-time", s)
	}

	normalized := strings.ReplaceAll(s, "z", "Z")

	parsed, err := time.Parse(timeParseLayout, normalized)

	if err != nil {
		parsed, err = time.Parse(timeParseLayout, strings.Replace(normalized, ":60", ":59", 1))
	}

	if err != nil {
		return ZeroTime, errTimeFn("%q: %w", s, err)
	}

	return Time(time.Date(1, 1, 1, parsed.Hour(), parsed.Minute(), parsed.Second(), parsed.Nanosecond(), parsed.Location())), nil
}

// MustParseTime is like ParseTime but panics on error.
func MustParseTime(s string) Time {
	t, err := ParseTime(s)

	if err != nil {
		panic(err)
	}

	return t
}
