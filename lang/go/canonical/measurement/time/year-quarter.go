package time

// Source of truth: canonical-entities/docs/measurement/time/year-quarter.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	// ErrInvalidYearQuarter is wrapped by every YearQuarter error.
	ErrInvalidYearQuarter = errorer.New("invalid year quarter")
	ErrYearQuarterYear    = errorer.New("year")
	ErrYearQuarterQuarter = errorer.New("quarter")

	errInvalidYearQuarterFn = errorer.Func(ErrInvalidYearQuarter)
	errYearQuarterYearFn    = errorer.Func(ErrInvalidYearQuarter, ErrYearQuarterYear)
	errYearQuarterQuarterFn = errorer.Func(ErrInvalidYearQuarter, ErrYearQuarterQuarter)
)

// YearQuarter is a calendar quarter of a specific Year, e.g. the second
// quarter of 2026, written 2026-Q2.
type YearQuarter struct {
	Year    Year    `json:"year"`
	Quarter Quarter `json:"quarter"`
}

// String returns the written form, e.g. 2026-Q2.
func (this YearQuarter) String() string {
	return this.Year.String() + "-" + this.Quarter.String()
}

// Compare returns -1, 0 or 1 as this YearQuarter comes before, is the same as
// or comes after other, comparing by Year and then by Quarter.
func (this YearQuarter) Compare(other YearQuarter) int {
	if c := this.Year.Compare(other.Year); c != 0 {
		return c
	}

	switch {
	case this.Quarter.Number < other.Quarter.Number:
		return -1
	case this.Quarter.Number > other.Quarter.Number:
		return 1
	default:
		return 0
	}
}

// Validate checks every field and returns all failures joined together.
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

// MarshalText implements encoding.TextMarshaler.
func (this YearQuarter) MarshalText() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *YearQuarter) UnmarshalText(b []byte) error {
	y, err := ParseYearQuarter(string(b))

	if err != nil {
		return err
	}

	*this = y
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this YearQuarter) MarshalJSON() ([]byte, error) {
	if err := this.Validate(); err != nil {
		return nil, err
	}

	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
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

// ParseYearQuarter reads the written form, accepting a lowercase q, e.g.
// 2026-q2.
func ParseYearQuarter(s string) (YearQuarter, error) {
	i := strings.LastIndex(s, "-")

	if i < 0 {
		return YearQuarter{}, errInvalidYearQuarterFn("%q is not a year quarter", s)
	}

	year, err := ParseYear(s[:i])

	if err != nil {
		return YearQuarter{}, errYearQuarterYearFn("%w", err)
	}

	quarter, err := ParseQuarter(s[i+1:])

	if err != nil {
		return YearQuarter{}, errYearQuarterQuarterFn("%w", err)
	}

	return YearQuarter{Year: year, Quarter: quarter}, nil
}

// MustParseYearQuarter is like ParseYearQuarter but panics on error.
func MustParseYearQuarter(s string) YearQuarter {
	y, err := ParseYearQuarter(s)

	if err != nil {
		panic(err)
	}

	return y
}

// NewYearQuarter returns a validated YearQuarter.
func NewYearQuarter(year Year, quarter Quarter) (YearQuarter, error) {
	yq := YearQuarter{Year: year, Quarter: quarter}

	if err := yq.Validate(); err != nil {
		return YearQuarter{}, err
	}

	return yq, nil
}

// MustNewYearQuarter is like NewYearQuarter but panics if the value is invalid.
func MustNewYearQuarter(year Year, quarter Quarter) YearQuarter {
	y, err := NewYearQuarter(year, quarter)

	if err != nil {
		panic(err)
	}

	return y
}

// next returns the following year quarter, after Q4 continuing at Q1 of the
// next year.
func (this YearQuarter) next() YearQuarter {
	if this.Quarter.Number == 4 {
		return YearQuarter{Year: Year{Year: this.Year.Year + 1}, Quarter: Q1}
	}

	return YearQuarter{Year: this.Year, Quarter: Quarter{Number: this.Quarter.Number + 1}}
}
