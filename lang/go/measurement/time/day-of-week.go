package time

// Source of truth: canonical-entities/docs/measurement/time/day-of-week.md

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	dayOfWeekNameValidation         = validation.String[string]("name").OneOf("Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday")
	dayOfWeekAbbreviationValidation = validation.String[string]("abbreviation").OneOf("Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun")

	// ErrInvalidDayOfWeek is wrapped by every DayOfWeek error.
	ErrInvalidDayOfWeek      = errorer.New("invalid day of week")
	ErrDayOfWeekName         = errorer.New("name")
	ErrDayOfWeekAbbreviation = errorer.New("abbreviation")
	ErrDayOfWeekMismatch     = errorer.New("name and abbreviation must name the same day")

	errInvalidDayOfWeekFn      = errorer.Func(ErrInvalidDayOfWeek)
	errDayOfWeekNameFn         = errorer.Func(ErrInvalidDayOfWeek, ErrDayOfWeekName)
	errDayOfWeekAbbreviationFn = errorer.Func(ErrInvalidDayOfWeek, ErrDayOfWeekAbbreviation)
	errDayOfWeekMismatchFn     = errorer.Func(ErrInvalidDayOfWeek, ErrDayOfWeekMismatch)
)

var (
	Monday    = DayOfWeek{Name: "Monday", Abbreviation: "Mon"}
	Tuesday   = DayOfWeek{Name: "Tuesday", Abbreviation: "Tue"}
	Wednesday = DayOfWeek{Name: "Wednesday", Abbreviation: "Wed"}
	Thursday  = DayOfWeek{Name: "Thursday", Abbreviation: "Thu"}
	Friday    = DayOfWeek{Name: "Friday", Abbreviation: "Fri"}
	Saturday  = DayOfWeek{Name: "Saturday", Abbreviation: "Sat"}
	Sunday    = DayOfWeek{Name: "Sunday", Abbreviation: "Sun"}

	// DaysOfWeek lists every DayOfWeek in ISO 8601 order, Monday first.
	DaysOfWeek = []DayOfWeek{Monday, Tuesday, Wednesday, Thursday, Friday, Saturday, Sunday}
)

// DayOfWeek is a day of the week, given by its English name and abbreviation,
// with no date. Days are numbered as ISO 8601-1 numbers them, 1 (Monday)
// through 7 (Sunday).
type DayOfWeek struct {
	Name         string `json:"name"`
	Abbreviation string `json:"abbreviation"`
}

// Number returns the ISO 8601-1 day number, or 0 when the DayOfWeek is not one
// of the seven days.
func (this DayOfWeek) Number() int {
	for i, day := range DaysOfWeek {
		if this.Name == day.Name {
			return i + 1
		}
	}

	return 0
}

// String returns the English name, e.g. Monday.
func (this DayOfWeek) String() string {
	return this.Name
}

// Validate checks every field and returns all failures joined together.
func (this DayOfWeek) Validate() error {
	var errs []error

	if err := dayOfWeekNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errDayOfWeekNameFn("%w", err))
	}

	if err := dayOfWeekAbbreviationValidation.Validate(this.Abbreviation); err != nil {
		errs = append(errs, errDayOfWeekAbbreviationFn("%w", err))
	}

	if this.Number() != 0 {
		if abbreviation := DaysOfWeek[this.Number()-1].Abbreviation; abbreviation != this.Abbreviation {
			errs = append(errs, errDayOfWeekMismatchFn("%q and %q name different days", this.Name, this.Abbreviation))
		}
	}

	return errorer.Join(errs...)
}

// MarshalText implements encoding.TextMarshaler.
func (this DayOfWeek) MarshalText() ([]byte, error) {
	return []byte(this.String()), nil
}

// UnmarshalText implements encoding.TextUnmarshaler and validates the input.
func (this *DayOfWeek) UnmarshalText(b []byte) error {
	d, err := ParseDayOfWeek(string(b))

	if err != nil {
		return err
	}

	*this = d
	return nil
}

// MarshalJSON implements json.Marshaler.
func (this DayOfWeek) MarshalJSON() ([]byte, error) {
	return json.Marshal(this.String())
}

// UnmarshalJSON implements json.Unmarshaler. The receiver is unchanged on
// error or JSON null.
func (this *DayOfWeek) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var s string

	if err := json.Unmarshal(data, &s); err != nil {
		return errInvalidDayOfWeekFn("%w", err)
	}

	return this.UnmarshalText([]byte(s))
}

// ParseDayOfWeek reads the full name or the abbreviation, ignoring case, e.g.
// mon or MONDAY.
func ParseDayOfWeek(s string) (DayOfWeek, error) {
	for _, day := range DaysOfWeek {
		if strings.EqualFold(s, day.Name) || strings.EqualFold(s, day.Abbreviation) {
			return day, nil
		}
	}

	return DayOfWeek{}, errInvalidDayOfWeekFn("%q is not a day of the week", s)
}

// MustParseDayOfWeek is like ParseDayOfWeek but panics on error.
func MustParseDayOfWeek(s string) DayOfWeek {
	d, err := ParseDayOfWeek(s)

	if err != nil {
		panic(err)
	}

	return d
}

// NewDayOfWeek returns a validated DayOfWeek for the given name and
// abbreviation.
func NewDayOfWeek(name, abbreviation string) (DayOfWeek, error) {
	day := DayOfWeek{Name: name, Abbreviation: abbreviation}

	if err := day.Validate(); err != nil {
		return DayOfWeek{}, err
	}

	return day, nil
}

// MustNewDayOfWeek is like NewDayOfWeek but panics if the DayOfWeek is invalid.
func MustNewDayOfWeek(name, abbreviation string) DayOfWeek {
	day, err := NewDayOfWeek(name, abbreviation)

	if err != nil {
		panic(err)
	}

	return day
}
