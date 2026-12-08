// Package description implements the Description data type.
//
// Source of truth: canonical-entities/docs/util/description.md
package description

import (
	"database/sql/driver"
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalid is returned when a value is not a valid Description.
	ErrInvalid   = errorer.New("invalid description")
	errInvalidFn = errorer.Func(ErrInvalid)

	descriptionValidation = validation.String[string]("description").Min(1).Max(250)
)

// Description is plain text describing an entity, 1 to 250 characters
// (runes, not bytes). The zero value is the empty string, which is not valid.
//
// It serializes as a string.
type Description string

// String returns the Description as a string.
func (this Description) String() string {
	return string(this)
}

// IsZero reports whether the Description is the empty string.
func (this Description) IsZero() bool {
	return this == ""
}

// Validate returns an error wrapping ErrInvalid unless the Description is 1 to
// 250 characters long.
func (this Description) Validate() error {
	if err := descriptionValidation.Validate(string(this)); err != nil {
		return errInvalidFn("%w", err)
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (this Description) MarshalText() ([]byte, error) {
	return []byte(this), nil
}

// UnmarshalText implements encoding.TextUnmarshaler. It trims and validates
// the input.
func (this *Description) UnmarshalText(b []byte) error {
	d, err := Parse(string(b))

	if err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the Description as a JSON string.
func (this Description) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(this))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string holding
// a valid Description, trimmed first. A JSON null leaves the Description
// unchanged.
func (this *Description) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer, so a Description can be a query parameter.
func (this Description) Value() (driver.Value, error) {
	return string(this), nil
}

// Scan implements sql.Scanner. It accepts a string or []byte and validates it
// like Parse.
func (this *Description) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return this.UnmarshalText([]byte(v))
	case []byte:
		return this.UnmarshalText(v)
	default:
		return errInvalidFn("cannot scan %T", src)
	}
}

// Parse returns the Description for s. Whitespace is trimmed from both ends
// before validating. It returns an error wrapping ErrInvalid if the trimmed
// text is not 1 to 250 characters long.
func Parse(s string) (Description, error) {
	d := Description(strings.TrimSpace(s))

	if err := d.Validate(); err != nil {
		return "", err
	}

	return d, nil
}

// MustParse is like Parse but panics if s is not a valid Description.
func MustParse(s string) Description {
	d, err := Parse(s)

	if err != nil {
		panic(err)
	}

	return d
}
