package time

// Source of truth: canonical-entities/docs/measurement/time/month.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	monthNameValidation         = validation.String[string]("name").OneOf("January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December")
	monthAbbreviationValidation = validation.String[string]("abbreviation").OneOf("Jan", "Feb", "Mar", "Apr", "May", "Jun", "Jul", "Aug", "Sep", "Oct", "Nov", "Dec")

	// ErrInvalidMonth is wrapped by every Month error.
	ErrInvalidMonth      = errorer.New("invalid month")
	ErrMonthName         = errorer.New("name")
	ErrMonthAbbreviation = errorer.New("abbreviation")
	ErrMonthMismatch     = errorer.New("name and abbreviation must name the same month")

	errInvalidMonthFn      = errorer.Func(ErrInvalidMonth)
	errMonthNameFn         = errorer.Func(ErrInvalidMonth, ErrMonthName)
	errMonthAbbreviationFn = errorer.Func(ErrInvalidMonth, ErrMonthAbbreviation)
	errMonthMismatchFn     = errorer.Func(ErrInvalidMonth, ErrMonthMismatch)
)

var (
	January   = Month{Name: "January", Abbreviation: "Jan"}
	February  = Month{Name: "February", Abbreviation: "Feb"}
	March     = Month{Name: "March", Abbreviation: "Mar"}
	April     = Month{Name: "April", Abbreviation: "Apr"}
	May       = Month{Name: "May", Abbreviation: "May"}
	June      = Month{Name: "June", Abbreviation: "Jun"}
	July      = Month{Name: "July", Abbreviation: "Jul"}
	August    = Month{Name: "August", Abbreviation: "Aug"}
	September = Month{Name: "September", Abbreviation: "Sep"}
	October   = Month{Name: "October", Abbreviation: "Oct"}
	November  = Month{Name: "November", Abbreviation: "Nov"}
	December  = Month{Name: "December", Abbreviation: "Dec"}

	// MonthsOfYear lists every Month in calendar order, January first.
	MonthsOfYear = []Month{January, February, March, April, May, June, July, August, September, October, November, December}
)

// Month is a month of the year, given by its English name and abbreviation,
// with no year. Months are numbered as ISO 8601-1 numbers them, 1 (January)
// through 12 (December).
type Month struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

// Number returns the ISO 8601-1 month number, or 0 when the Month is not one
// of the twelve months.
func (this Month) Number() int {
	for i, month := range MonthsOfYear {
		if this.Name == month.Name {
			return i + 1
		}
	}

	return 0
}

// String returns the English name, e.g. September.
func (this Month) String() string {
	return this.Name
}

// Validate checks every field and returns all failures joined together.
func (this Month) Validate() error {
	var errs []error

	if err := monthNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errMonthNameFn("%w", err))
	}

	if err := monthAbbreviationValidation.Validate(this.Abbreviation); err != nil {
		errs = append(errs, errMonthAbbreviationFn("%w", err))
	}

	if this.Number() != 0 {
		if abbreviation := MonthsOfYear[this.Number()-1].Abbreviation; abbreviation != this.Abbreviation {
			errs = append(errs, errMonthMismatchFn("%q and %q name different months", this.Name, this.Abbreviation))
		}
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler.
func (this Month) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *Month) UnmarshalText(b []byte) error {
	m, err := ParseMonth(string(b))

	if err != nil {
		return err
	}

	*this = m
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this Month) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *Month) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidMonthFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseMonth reads the full name or the abbreviation, ignoring case, e.g. sep
// or SEPTEMBER.
func ParseMonth(s string) (Month, error) {
	for _, month := range MonthsOfYear {
		if strings.EqualFold(s, month.Name) || strings.EqualFold(s, month.Abbreviation) {
			return month, nil
		}
	}

	return Month{}, errInvalidMonthFn("%q is not a month", s)
}

// MustParseMonth is like ParseMonth but panics on error.
func MustParseMonth(s string) Month {
	m, err := ParseMonth(s)

	if err != nil {
		panic(err)
	}

	return m
}

// NewMonth returns a validated Month for the given name and abbreviation.
func NewMonth(name, abbreviation string) (Month, error) {
	month := Month{Name: name, Abbreviation: abbreviation}

	if err := month.Validate(); err != nil {
		return Month{}, err
	}

	return month, nil
}

// MustNewMonth is like NewMonth but panics if the Month is invalid.
func MustNewMonth(name, abbreviation string) Month {
	month, err := NewMonth(name, abbreviation)

	if err != nil {
		panic(err)
	}

	return month
}
