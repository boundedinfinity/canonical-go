package id

// Source of truth: canonical-entities/docs/id/uniform-resource-identifier.md

import (
	"database/sql/driver"
	"encoding/json"
	"net/url"
	"regexp"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	uriPattern = regexp.MustCompile("^[a-zA-Z][a-zA-Z0-9+.-]*:[a-zA-Z0-9!#$%&'()*+,\\-./:;=?@_~\\[\\]]*$")

	// ErrInvalidURI is returned when a value is not a valid URI.
	ErrInvalidURI   = errorer.New("invalid uniform resource identifier")
	errInvalidURIFn = errorer.Func(ErrInvalidURI)
)

// URI is an RFC 3986 URI: a scheme, a colon, then the scheme-specific part,
// with an optional query and fragment.
type URI string

// String returns the URI as a string.
func (this URI) String() string {
	return string(this)
}

// IsZero reports whether the URI is empty.
func (this URI) IsZero() bool {
	return this == ""
}

// Scheme returns the URI's scheme, lowercased.
func (this URI) Scheme() string {
	i := strings.IndexByte(string(this), ':')

	if i < 0 {
		return ""
	}

	return strings.ToLower(string(this)[:i])
}

// Validate checks the length, the RFC 3986 character grammar, and that the URI
// parses with a scheme set.
func (this URI) Validate() error {
	s := string(this)

	if len([]rune(s)) < 1 || len([]rune(s)) > 8000 {
		return errInvalidURIFn("length must be between 1 and 8000 characters")
	}

	if !uriPattern.MatchString(s) {
		return errInvalidURIFn("%q does not match the URI grammar", s)
	}

	parsed, err := url.Parse(s)

	if err != nil {
		return errInvalidURIFn("%q: %w", s, err)
	}

	if parsed.Scheme == "" {
		return errInvalidURIFn("%q has no scheme", s)
	}

	return nil
}

// Normalize returns the URI in RFC 3986's syntax-based normal form: the scheme
// and host lowercased, percent-encoding hex digits uppercased, percent-encoded
// unreserved characters decoded, and "." and ".." path segments removed.
func (this URI) Normalize() URI {
	parsed, err := url.Parse(string(this))

	if err != nil {
		return this
	}

	parsed.Scheme = strings.ToLower(parsed.Scheme)

	if parsed.Host != "" {
		host := strings.ToLower(parsed.Hostname())
		if port := parsed.Port(); port != "" {
			parsed.Host = host + ":" + port
		} else {
			parsed.Host = host
		}
	}

	escapedPath := normalizePath(parsed.EscapedPath())
	if decoded, err := url.PathUnescape(escapedPath); err == nil {
		parsed.Path = decoded
		parsed.RawPath = escapedPath
	}
	parsed.RawQuery = normalizePercent(parsed.RawQuery)

	if parsed.Fragment != "" {
		parsed.Fragment = normalizePercent(parsed.Fragment)
	}

	return URI(parsed.String())
}

func normalizePercent(s string) string {
	var b strings.Builder

	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			hex := strings.ToUpper(s[i+1 : i+3])
			value, ok := hexValue(hex)

			if ok {
				if unreserved(byte(value)) {
					b.WriteByte(byte(value))
				} else {
					b.WriteByte('%')
					b.WriteString(hex)
				}

				i += 2
				continue
			}
		}

		b.WriteByte(s[i])
	}

	return b.String()
}

func normalizePath(p string) string {
	segments := strings.Split(p, "/")
	out := make([]string, 0, len(segments))

	for _, segment := range segments {
		segment = normalizePercent(segment)

		switch segment {
		case ".":
			continue
		case "..":
			if len(out) > 0 && out[len(out)-1] != "" {
				out = out[:len(out)-1]
				continue
			}
		}

		out = append(out, segment)
	}

	normalized := strings.Join(out, "/")

	if strings.HasPrefix(p, "/") && !strings.HasPrefix(normalized, "/") {
		normalized = "/" + normalized
	}

	return normalized
}

func normalizePercentToURI(s string) URI { return URI(normalizePercent(s)) }

func unreserved(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z') || (b >= '0' && b <= '9') ||
		b == '-' || b == '.' || b == '_' || b == '~'
}

func hexValue(s string) (int, bool) {
	value := 0

	for i := 0; i < len(s); i++ {
		var digit int
		switch {
		case s[i] >= '0' && s[i] <= '9':
			digit = int(s[i] - '0')
		case s[i] >= 'A' && s[i] <= 'F':
			digit = int(s[i]-'A') + 10
		default:
			return 0, false
		}
		value = value*16 + digit
	}

	return value, true
}

// MarshalText implements encoding.TextMarshaler.
func (this URI) MarshalText() ([]byte, error) {
	return []byte(this), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *URI) UnmarshalText(b []byte) error {
	uri, err := ParseURI(string(b))

	if err != nil {
		return err
	}

	*this = uri
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this URI) MarshalJSON() ([]byte, error) {
	return json.Marshal(string(this))
}

// UnmarshalJSON implements json.Unmarshaler. A JSON null leaves the URI
// unchanged.
func (this *URI) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidURIFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// Value implements driver.Valuer.
func (this URI) Value() (driver.Value, error) {
	return string(this), nil
}

// Scan implements sql.Scanner.
func (this *URI) Scan(src any) error {
	switch v := src.(type) {
	case string:
		return this.UnmarshalText([]byte(v))
	case []byte:
		return this.UnmarshalText(v)
	default:
		return errInvalidURIFn("cannot scan %T", src)
	}
}

// ParseURI returns the URI for s. It trims surrounding whitespace first.
func ParseURI(s string) (URI, error) {
	uri := URI(strings.TrimSpace(s))

	if err := uri.Validate(); err != nil {
		return "", err
	}

	return uri, nil
}

// MustParseURI is like ParseURI but panics if s is not a valid URI.
func MustParseURI(s string) URI {
	uri, err := ParseURI(s)

	if err != nil {
		panic(err)
	}

	return uri
}
