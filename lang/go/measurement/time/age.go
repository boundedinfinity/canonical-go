package time

// Source of truth: domain-model/measurement/time/age.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ageNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidAge is wrapped by every Age validation error. The field
	// sentinel ErrName is shared with TimeZone.
	ErrInvalidAge = errorer.New("invalid age")
	ErrRange      = errorer.New("range")
	ErrUnbounded  = errorer.New("must have a start, an end, or both")

	errAgeNameFn      = errorer.Func(ErrInvalidAge, ErrName)
	errAgeRangeFn     = errorer.Func(ErrInvalidAge, ErrRange)
	errAgeUnboundedFn = errorer.Func(ErrInvalidAge, ErrRange, ErrUnbounded)
)

// Age is a named historical age or era, such as the Bronze Age, and the years
// it spans. Its natural key is Name; it has no Id.
type Age struct {
	Name  string    `json:"name"`
	Range YearRange `json:"range"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidAge and the field's sentinel (ErrName or
// ErrRange). A Range with neither a Start nor an End also wraps ErrUnbounded.
// Lengths are counted in characters (runes), not bytes.
func (this Age) Validate() error {
	var errs []error

	if err := ageNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errAgeNameFn("%w", err))
	}

	if err := this.Range.Validate(); err != nil {
		errs = append(errs, errAgeRangeFn("%w", err))
	}

	if !this.Range.Start.Defined() && !this.Range.End.Defined() {
		errs = append(errs, errAgeUnboundedFn("%q", this.Name))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Age) MarshalJSON() ([]byte, error) {
	type alias Age
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Age.
// A JSON null leaves the Age unchanged.
func (this *Age) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Age
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	age := Age(decoded)

	if err := age.Validate(); err != nil {
		return err
	}

	*this = age
	return nil
}

// NewAge returns a validated Age.
func NewAge(name string, years YearRange) (Age, error) {
	age := Age{
		Name:  name,
		Range: years,
	}

	if err := age.Validate(); err != nil {
		return Age{}, err
	}

	return age, nil
}

// MustNewAge is like NewAge but panics if the Age is invalid.
func MustNewAge(name string, years YearRange) Age {
	age, err := NewAge(name, years)

	if err != nil {
		panic(err)
	}

	return age
}
