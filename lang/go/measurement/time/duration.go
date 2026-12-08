package time

// Source of truth: canonical-entities/docs/measurement/time/duration.md

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// durationPattern is the spec's validation rule.
	durationPattern = regexp.MustCompile(`^P(([0-9]+Y([0-9]+M([0-9]+D)?)?|[0-9]+M([0-9]+D)?|[0-9]+D)(T([0-9]+H([0-9]+M([0-9]+S)?)?|[0-9]+M([0-9]+S)?|[0-9]+S))?|T([0-9]+H([0-9]+M([0-9]+S)?)?|[0-9]+M([0-9]+S)?|[0-9]+S)|[0-9]+W)$`)

	// ErrInvalidDuration is wrapped by every Duration error.
	ErrInvalidDuration = errorer.New("invalid duration")

	errDurationFn = errorer.Func(ErrInvalidDuration)
)

// ZeroDuration is the zero value. It is not a valid Duration.
var ZeroDuration = Duration("")

// Duration is a length of time written as in RFC 3339 Appendix A, e.g. P1Y2M
// or PT90M.
type Duration string

// String returns the written form.
func (this Duration) String() string {
	return string(this)
}

// IsZero reports whether the Duration is the zero value.
func (this Duration) IsZero() bool {
	return this == ""
}

// Validate returns an error wrapping ErrInvalidDuration unless the value
// matches the RFC 3339 Appendix A duration format.
func (this Duration) Validate() error {
	if !durationPattern.MatchString(string(this)) {
		return errDurationFn("%q is not an RFC 3339 duration", string(this))
	}

	return nil
}

// parts returns the duration's components. It assumes the value is valid.
func (this Duration) parts() durationParts {
	var result durationParts

	s := string(this)
	number := 0
	inTime := false

	for i := 1; i < len(s); i++ {
		c := s[i]

		if c == 'T' {
			inTime = true
			continue
		}

		if c >= '0' && c <= '9' {
			number = number*10 + int(c-'0')
			continue
		}

		switch {
		case inTime && c == 'H':
			result.hours = number
		case inTime && c == 'M':
			result.minutes = number
		case inTime && c == 'S':
			result.seconds = number
		case c == 'Y':
			result.years = number
		case c == 'M':
			result.months = number
		case c == 'D':
			result.days = number
		case c == 'W':
			result.weeks = number
		}

		number = 0
	}

	return result
}

// MarshalText implements encoding.TextMarshaler.
func (this Duration) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Duration) UnmarshalText(b []byte) error {
	d, err := ParseDuration(string(b))

	if err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this Duration) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *Duration) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errDurationFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseDuration returns the Duration written in s.
func ParseDuration(s string) (Duration, error) {
	d := Duration(s)

	if err := d.Validate(); err != nil {
		return ZeroDuration, err
	}

	return d, nil
}

// MustParseDuration is like ParseDuration but panics on error.
func MustParseDuration(s string) Duration {
	d, err := ParseDuration(s)

	if err != nil {
		panic(err)
	}

	return d
}

// durationParts holds a Duration's whole-number components.
type durationParts struct {
	years   int
	months  int
	weeks   int
	days    int
	hours   int
	minutes int
	seconds int
}
