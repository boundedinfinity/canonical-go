// Package id implements the ID data type.
//
// Source of truth: canonical-entities/docs/id/id.md
package id

import (
	"database/sql/driver"
	"encoding/json"
	"regexp"
	"strings"
	"uuid"

	"github.com/boundedinfinity/go-commoner/errorer"
)

// ErrInvalid is returned when a value is not a valid ID.
var ErrInvalid = errorer.New("invalid id")
var errInvalidFn = errorer.Func(ErrInvalid)

// pattern is the spec's validation rule: a lowercase, hyphenated UUID version 4,
// or the Nil UUID.
var pattern = regexp.MustCompile(`^([0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}|00000000-0000-0000-0000-000000000000)$`)

// ID is a unique identifier, formatted as a version 4 UUID (RFC 9562).
// The zero value is the Nil UUID, which means no ID has been assigned yet.
//
// It serializes as a string, e.g. "f47ac10b-58cc-4372-a567-0e02b2c3d479".
type ID uuid.UUID

// String returns the lowercase hex-and-hyphen representation of the ID.
func (this ID) String() string {
	return uuid.UUID(this).String()
}

// IsZero reports whether the ID is the Nil UUID, i.e. not assigned yet.
func (this ID) IsZero() bool {
	return this == Zero()
}

// Validate returns an error wrapping ErrInvalid unless the ID is a UUID
// version 4 or the Nil UUID.
func (this ID) Validate() error {
	if s := this.String(); !pattern.MatchString(s) {
		return errInvalidFn("%q: must be a UUID version 4 or the Nil UUID", s)
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler, so the ID serializes as a string.
func (this ID) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// Value implements driver.Valuer, so an ID can be a SQL parameter.
func (this ID) Value() (driver.Value, error) {
	return this.String(), nil
}

// Scan implements sql.Scanner, accepting a string or bytes and validating it
// like Parse does.
func (this *ID) Scan(src any) error {
	switch value := src.(type) {
	case string:
		parsed, err := Parse(value)

		if err != nil {
			return err
		}

		*this = parsed
		return nil
	case []byte:
		return this.Scan(string(value))
	case nil:
		return errInvalidFn("cannot scan NULL into an ID")
	default:
		return errInvalidFn("cannot scan %T into an ID", src)
	}
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *ID) UnmarshalText(b []byte) error {
	id, err := Parse(string(b))

	if err != nil {
		return err
	}

	*this = id
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the ID as a JSON string.
func (this ID) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string
// holding a valid ID. A JSON null leaves the ID unchanged.
func (this *ID) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Random returns a new random UUID version 4. It never returns the Nil UUID.
func Random() ID {
	return ID(uuid.NewV4())
}

// Zero returns the Nil UUID, the ID of something that has not been assigned
// an ID yet.
func Zero() ID {
	return ID{}
}

// Parse returns the ID represented by s. The input is lowercased before it is
// validated, so uppercase IDs from other systems are accepted, but the result
// is always stored and written in lowercase. It returns an error wrapping
// ErrInvalid if s is not a UUID version 4 or the Nil UUID.
func Parse(s string) (ID, error) {
	lower := strings.ToLower(s)

	if !pattern.MatchString(lower) {
		return Zero(), errInvalidFn("%q: must be a UUID version 4 or the Nil UUID", s)
	}

	u, err := uuid.Parse(lower)

	if err != nil {
		return Zero(), errInvalidFn("%q: %w", s, err)
	}

	return ID(u), nil
}

// MustParse is like Parse but panics if s is not a valid ID.
func MustParse(s string) ID {
	id, err := Parse(s)

	if err != nil {
		panic(err)
	}

	return id
}
