package time

// Source of truth: canonical-entities/docs/measurement/time/time-zone.md

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"time"
	_ "time/tzdata"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	timeZoneIdentifierValidation = validation.String[string]("identifier").Min(1).Max(255).Match(regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_+-]*(/[A-Za-z0-9_+-]+)*$`))
	timeZoneNameValidation       = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidTimeZone is wrapped by every TimeZone error.
	ErrInvalidTimeZone    = errorer.New("invalid time zone")
	ErrTimeZoneIdentifier = errorer.New("identifier")
	ErrTimeZoneName       = errorer.New("name")
	ErrTimeZoneDatabase   = errorer.New("identifier must exist in the time zone database")

	errInvalidTimeZoneFn    = errorer.Func(ErrInvalidTimeZone)
	errTimeZoneIdentifierFn = errorer.Func(ErrInvalidTimeZone, ErrTimeZoneIdentifier)
	errTimeZoneNameFn       = errorer.Func(ErrInvalidTimeZone, ErrTimeZoneName)
	errTimeZoneDatabaseFn   = errorer.Func(ErrInvalidTimeZone, ErrTimeZoneDatabase)
)

// TimeZone is a region of the world that keeps one clock, named by its
// identifier in the IANA time zone database, e.g. America/Chicago.
//
// It serializes as the identifier alone.
type TimeZone struct {
	Identifier string                  `json:"identifier"`
	Name       optioner.Option[string] `json:"name,omitzero"`
}

// String returns the identifier.
func (this TimeZone) String() string {
	return this.Identifier
}

// Validate checks every field and returns all failures joined together.
func (this TimeZone) Validate() error {
	var errs []error

	if err := timeZoneIdentifierValidation.Validate(this.Identifier); err != nil {
		errs = append(errs, errTimeZoneIdentifierFn("%w", err))
	} else if _, err := time.LoadLocation(this.Identifier); err != nil {
		errs = append(errs, errTimeZoneDatabaseFn("%q: %w", this.Identifier, err))
	}

	if this.Name.Defined() {
		if err := timeZoneNameValidation.Validate(this.Name.Get()); err != nil {
			errs = append(errs, errTimeZoneNameFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// OffsetAt returns the zone's offset from UTC at that moment, e.g. -06:00 or Z.
func (this TimeZone) OffsetAt(d DateTime) (string, error) {
	location, err := this.location()

	if err != nil {
		return "", err
	}

	_, offset := time.Time(d).In(location).Zone()

	return formatTimeZoneOffset(offset), nil
}

// AbbreviationAt returns the zone's abbreviation at that moment, e.g. CST.
func (this TimeZone) AbbreviationAt(d DateTime) (string, error) {
	loc, err := this.location()

	if err != nil {
		return "", err
	}

	abbreviation, _ := time.Time(d).In(loc).Zone()

	return abbreviation, nil
}

func (this TimeZone) location() (*time.Location, error) {
	location, err := time.LoadLocation(this.Identifier)

	if err != nil {
		return nil, errTimeZoneDatabaseFn("%q: %w", this.Identifier, err)
	}

	return location, nil
}

// MarshalText implements encoding.TextMarshaler.
func (this TimeZone) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *TimeZone) UnmarshalText(b []byte) error {
	t, err := ParseTimeZone(string(b))

	if err != nil {
		return err
	}

	*this = t
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this TimeZone) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *TimeZone) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidTimeZoneFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseTimeZone returns the TimeZone for an IANA identifier, e.g.
// America/Chicago.
func ParseTimeZone(s string) (TimeZone, error) {
	tz := TimeZone{Identifier: s}

	if err := tz.Validate(); err != nil {
		return TimeZone{}, err
	}

	return tz, nil
}

// MustParseTimeZone is like ParseTimeZone but panics on error.
func MustParseTimeZone(s string) TimeZone {
	tz, err := ParseTimeZone(s)

	if err != nil {
		panic(err)
	}

	return tz
}

// NewTimeZone returns a validated TimeZone. An empty name means the identifier
// is all that's known.
func NewTimeZone(identifier, name string) (TimeZone, error) {
	tz := TimeZone{Identifier: identifier, Name: optioner.OfZero(strings.TrimSpace(name))}

	if err := tz.Validate(); err != nil {
		return TimeZone{}, err
	}

	return tz, nil
}

// MustNewTimeZone is like NewTimeZone but panics if the TimeZone is invalid.
func MustNewTimeZone(identifier, name string) TimeZone {
	tz, err := NewTimeZone(identifier, name)

	if err != nil {
		panic(err)
	}

	return tz
}

func formatTimeZoneOffset(seconds int) string {
	if seconds == 0 {
		return "Z"
	}

	sign := "+"

	if seconds < 0 {
		sign = "-"
		seconds = -seconds
	}

	return fmt.Sprintf("%s%02d:%02d", sign, seconds/3600, (seconds%3600)/60)
}
