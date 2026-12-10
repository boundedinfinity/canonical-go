package time

// Source of truth: canonical-entities/docs/measurement/time/partial-time.md

import (
	"encoding/json"
	"regexp"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// partialTimePattern is the spec's validation rule.
	partialTimePattern = regexp.MustCompile(`^([01][0-9]|2[0-3]):[0-5][0-9]:([0-5][0-9]|60)(\.[0-9]{1,9})?$`)

	// ErrInvalidPartialTime is wrapped by every PartialTime error.
	ErrInvalidPartialTime = errorer.New("invalid partial time")

	errPartialTimeFn = errorer.Func(ErrInvalidPartialTime)
)

// ZeroPartialTime is the zero value. It is not a valid PartialTime.
var ZeroPartialTime = PartialTime("")

// PartialTime is a time of day with no date and no offset from UTC, written as
// an RFC 3339 partial-time, e.g. 14:30:00 or 08:15:00.250.
type PartialTime string

// String returns the written form.
func (this PartialTime) String() string {
	return string(this)
}

// IsZero reports whether the PartialTime is the zero value.
func (this PartialTime) IsZero() bool {
	return this == ""
}

// Validate returns an error wrapping ErrInvalidPartialTime unless the value
// matches the RFC 3339 partial-time format.
func (this PartialTime) Validate() error {
	if !partialTimePattern.MatchString(string(this)) {
		return errPartialTimeFn("%q is not an RFC 3339 partial-time", string(this))
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (this PartialTime) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *PartialTime) UnmarshalText(b []byte) error {
	p, err := ParsePartialTime(string(b))

	if err != nil {
		return err
	}

	*this = p
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this PartialTime) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *PartialTime) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errPartialTimeFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParsePartialTime returns the PartialTime written in s.
func ParsePartialTime(s string) (PartialTime, error) {
	p := PartialTime(s)

	if err := p.Validate(); err != nil {
		return ZeroPartialTime, err
	}

	return p, nil
}

// MustParsePartialTime is like ParsePartialTime but panics on error.
func MustParsePartialTime(s string) PartialTime {
	p, err := ParsePartialTime(s)

	if err != nil {
		panic(err)
	}

	return p
}
