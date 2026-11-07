package time

// Source of truth: domain-model/measurement/time/year-quarter.md

import (
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"time"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	yearQuarterText = regexp.MustCompile(`^(-?[0-9]+)-([Qq][0-9]+)$`)

	// ErrInvalidYearQuarter is wrapped by every YearQuarter parse and
	// validation error.
	ErrInvalidYearQuarter = errorer.New("invalid year quarter")
	ErrYear               = errorer.New("year")
	ErrQuarter            = errorer.New("quarter")

	errInvalidYearQuarterFn = errorer.Func(ErrInvalidYearQuarter)
	errYearQuarterYearFn    = errorer.Func(ErrInvalidYearQuarter, ErrYear)
	errYearQuarterQuarterFn = errorer.Func(ErrInvalidYearQuarter, ErrQuarter)
)

// ZeroYearQuarter is the zero value. It is not a valid YearQuarter, because
// its Quarter is not set.
var ZeroYearQuarter = YearQuarter{}

// YearQuarter is a calendar quarter of a specific year, e.g. the second
// quarter of 2026.
//
// It serializes as a string, e.g. "2026-Q2".
type YearQuarter struct {
	Year    Year
	Quarter Quarter
}

// String returns the year and quarter, e.g. "2026-Q2".
func (this YearQuarter) String() string {
	return fmt.Sprintf("%s-%s", this.Year, this.Quarter)
}

// IsZero reports whether the YearQuarter is the zero value.
func (this YearQuarter) IsZero() bool {
	return this == ZeroYearQuarter
}

// Compare returns -1, 0, or 1 as this comes before, is the same as, or comes
// after other, comparing by Year and then by Quarter.
func (this YearQuarter) Compare(other YearQuarter) int {
	if c := cmp.Compare(this.Year, other.Year); c != 0 {
		return c
	}

	return cmp.Compare(this.Quarter, other.Quarter)
}

// Validate checks every component and returns all failures joined together.
// Each failure wraps ErrInvalidYearQuarter and the component's sentinel
// (ErrYear or ErrQuarter), plus the component's own error.
func (this YearQuarter) Validate() error {
	var errs []error

	if err := this.Year.Validate(); err != nil {
		errs = append(errs, errYearQuarterYearFn("%w", err))
	}

	if err := this.Quarter.Validate(); err != nil {
		errs = append(errs, errYearQuarterQuarterFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler, so the YearQuarter
// serializes as a string. It returns the validation error for an invalid
// YearQuarter.
func (this YearQuarter) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *YearQuarter) UnmarshalText(b []byte) error {
	yq, err := ParseYearQuarter(string(b))

	if err != nil {
		return err
	}

	*this = yq
	return nil
}

// MarshalJSON implements json.Marshaler, encoding the YearQuarter as a JSON
// string. It returns the validation error for an invalid YearQuarter.
func (this YearQuarter) MarshalJSON() ([]byte, error) {
	text, err := this.MarshalText()

	if err != nil {
		return nil, err
	}

	return json.Marshal(string(text))
}

// UnmarshalJSON implements json.Unmarshaler. It requires a JSON string
// containing a valid year quarter. A JSON null leaves the YearQuarter
// unchanged.
func (this *YearQuarter) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidYearQuarterFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// NewYearQuarter returns a validated YearQuarter.
func NewYearQuarter(year Year, quarter Quarter) (YearQuarter, error) {
	yq := YearQuarter{
		Year:    year,
		Quarter: quarter,
	}

	if err := yq.Validate(); err != nil {
		return ZeroYearQuarter, err
	}

	return yq, nil
}

// MustNewYearQuarter is like NewYearQuarter but panics if the YearQuarter is
// invalid.
func MustNewYearQuarter(year Year, quarter Quarter) YearQuarter {
	yq, err := NewYearQuarter(year, quarter)

	if err != nil {
		panic(err)
	}

	return yq
}

// YearQuarterOf returns the year and quarter of t, in t's own location.
func YearQuarterOf(t time.Time) YearQuarter {
	return YearQuarter{Year: NewYear(t), Quarter: NewQuarter(t)}
}

// ParseYearQuarter returns the YearQuarter represented by s, written
// "<year>-Q<quarter>" ("2026-Q2", "-500-q1").
// It returns an error wrapping ErrInvalidYearQuarter for anything else.
func ParseYearQuarter(s string) (YearQuarter, error) {
	match := yearQuarterText.FindStringSubmatch(s)

	if match == nil {
		return ZeroYearQuarter, errInvalidYearQuarterFn("%q", s)
	}

	year, err := ParseYear(match[1])

	if err != nil {
		return ZeroYearQuarter, errYearQuarterYearFn("%q: %w", s, err)
	}

	quarter, err := ParseQuarter(match[2])

	if err != nil {
		return ZeroYearQuarter, errYearQuarterQuarterFn("%q: %w", s, err)
	}

	return YearQuarter{Year: year, Quarter: quarter}, nil
}

// MustParseYearQuarter is like ParseYearQuarter but panics if s is not a
// valid year quarter.
func MustParseYearQuarter(s string) YearQuarter {
	yq, err := ParseYearQuarter(s)

	if err != nil {
		panic(err)
	}

	return yq
}
