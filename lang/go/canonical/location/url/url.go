// Package url implements the URL canonical-primitive.
//
// Source of truth: canonical-entities/docs/location/url/url.md
package url

import (
	"encoding/json"
	"net/url"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalid is returned when a value is not a valid URL.
	ErrInvalid   = errorer.New("invalid url")
	errInvalidFn = errorer.Func(ErrInvalid)
)

// URL is the address of a resource on the web, in canonical form: lowercase
// scheme and host, punycode hosts, no credentials, no default port, and a path
// of at least "/".
type URL string

// String returns the URL as a string.
func (this URL) String() string {
	return string(this)
}

// IsZero reports whether the URL is empty.
func (this URL) IsZero() bool {
	return this == ""
}

// Scheme returns the URL's scheme.
func (this URL) Scheme() string {
	return strings.ToLower(strings.SplitN(string(this), ":", 2)[0])
}

// Validate checks the canonical form of the URL.
func (this URL) Validate() error {
	s := string(this)

	if len([]rune(s)) < 1 || len([]rune(s)) > 2048 {
		return errInvalidFn("length must be between 1 and 2048 characters")
	}

	parsed, err := url.Parse(s)

	if err != nil {
		return errInvalidFn("%q: %w", s, err)
	}

	switch parsed.Scheme {
	case "http", "https":
	default:
		return errInvalidFn("%q: scheme must be http or https", s)
	}

	if parsed.User != nil {
		return errInvalidFn("%q: credentials are not allowed", s)
	}

	if parsed.Host != strings.ToLower(parsed.Host) {
		return errInvalidFn("%q: host must be lowercase", s)
	}

	if port := parsed.Port(); port != "" {
		if (parsed.Scheme == "http" && port == "80") || (parsed.Scheme == "https" && port == "443") {
			return errInvalidFn("%q: the default port is not allowed", s)
		}
	}

	if !strings.HasPrefix(parsed.EscapedPath(), "/") {
		return errInvalidFn("%q: the path must begin with /", s)
	}

	if parsed.String() != s {
		return errInvalidFn("%q is not in canonical form", s)
	}

	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (this URL) MarshalText() ([]byte, error) {
	return []byte(this), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *URL) UnmarshalText(b []byte) error {
	u, err := Parse(string(b))

	if err != nil {
		return err
	}

	*this = u
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this URL) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(this))
}

// UnmarshalJSON implements json.Unmarshaler. A JSON null leaves the URL
// unchanged.
func (this *URL) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Parse returns the URL for s, trimming surrounding whitespace. A looser
// input is not rewritten; it must already be canonical.
func Parse(s string) (URL, error) {
	u := URL(strings.TrimSpace(s))

	if err := u.Validate(); err != nil {
		return "", err
	}

	return u, nil
}

// MustParse is like Parse but panics if s is not a valid URL.
func MustParse(s string) URL {
	u, err := Parse(s)

	if err != nil {
		panic(err)
	}

	return u
}
