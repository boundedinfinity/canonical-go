package time

// Source of truth: canonical-entities/docs/measurement/time/historical-age.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	historicalAgeNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidHistoricalAge is wrapped by every HistoricalAge error.
	ErrInvalidHistoricalAge       = errorer.New("invalid historical age")
	ErrHistoricalAgeName          = errorer.New("name")
	ErrHistoricalAgeRange         = errorer.New("range")
	ErrHistoricalAgeRangeRequired = errorer.New("range must have a start, an end, or both")
	ErrHistoricalAgeNotFound      = errorer.New("no historical age has that name")

	errInvalidHistoricalAgeFn       = errorer.Func(ErrInvalidHistoricalAge)
	errHistoricalAgeIdFn            = errorer.Func(ErrInvalidHistoricalAge, id.ErrInvalid)
	errHistoricalAgeNameFn          = errorer.Func(ErrInvalidHistoricalAge, ErrHistoricalAgeName)
	errHistoricalAgeRangeFn         = errorer.Func(ErrInvalidHistoricalAge, ErrHistoricalAgeRange)
	errHistoricalAgeRangeRequiredFn = errorer.Func(ErrInvalidHistoricalAge, ErrHistoricalAgeRange, ErrHistoricalAgeRangeRequired)
	errHistoricalAgeNotFoundFn      = errorer.Func(ErrHistoricalAgeNotFound)
)

// HistoricalAge is a named historical age, such as the Stone Age or the
// Bronze Age, and the years it spans. The range may be open at either end.
type HistoricalAge struct {
	Id    id.ID     `json:"id"`
	Name  string    `json:"name"`
	Range YearRange `json:"range"`
}

// Validate checks every field and returns all failures joined together.
func (this HistoricalAge) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errHistoricalAgeIdFn("%w", err))
	}

	if err := historicalAgeNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errHistoricalAgeNameFn("%w", err))
	}

	if err := this.Range.Validate(); err != nil {
		errs = append(errs, errHistoricalAgeRangeFn("%w", err))
	} else if !this.Range.Start.Defined() && !this.Range.End.Defined() {
		errs = append(errs, errHistoricalAgeRangeRequiredFn("range must have a start, an end, or both"))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this HistoricalAge) MarshalJSON() ([]byte, error) {
	type alias HistoricalAge
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HistoricalAge) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HistoricalAge
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHistoricalAgeFn("%w", err)
	}

	age := HistoricalAge(decoded)

	if err := age.Validate(); err != nil {
		return err
	}

	*this = age
	return nil
}

// NewHistoricalAge returns a validated HistoricalAge with a new ID.
func NewHistoricalAge(name string, yearRange YearRange) (HistoricalAge, error) {
	age := HistoricalAge{Id: id.Random(), Name: name, Range: yearRange}

	if err := age.Validate(); err != nil {
		return HistoricalAge{}, err
	}

	return age, nil
}

// MustNewHistoricalAge is like NewHistoricalAge but panics if it is invalid.
func MustNewHistoricalAge(name string, yearRange YearRange) HistoricalAge {
	age, err := NewHistoricalAge(name, yearRange)

	if err != nil {
		panic(err)
	}

	return age
}
