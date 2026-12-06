// Package person implements the Person data type.
//
// Source of truth: domain-model/person/person.md
package person

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/canonical-go/lang/go/person/name"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	namesValidation = validation.Slice[name.NameRange]("names").Min(1)
	datesValidation = validation.Slice[time.NamedDate]("dates").Min(1)

	// ErrInvalid is wrapped by every Person validation error.
	ErrInvalid = errorer.New("invalid person")
	ErrId      = id.ErrInvalid
	ErrNames   = errorer.New("names")
	ErrDates   = errorer.New("dates")

	errIdFn    = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNamesFn = errorer.Func(ErrInvalid, ErrNames)
	errDatesFn = errorer.Func(ErrInvalid, ErrDates)
)

// Person is a person, with the names they have used and their important
// dates. The first of the Names is the person's legal name.
type Person struct {
	Id    id.ID                             `json:"id"`
	Names optioner.Option[[]name.NameRange] `json:"names,omitzero"`
	Dates optioner.Option[[]time.NamedDate] `json:"dates,omitzero"`
}

// LegalName returns the Name of the first of the Names, and true. It returns
// the zero Name and false when Names is not present.
func (this Person) LegalName() (name.Name, bool) {
	if this.Names.Empty() || len(this.Names.Get()) == 0 {
		return name.Name{}, false
	}

	return this.Names.Get()[0].Name, true
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalid and the field's sentinel (ErrId, ErrNames, or
// ErrDates), plus the nested model's own errors.
func (this Person) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.Names.Defined() {
		if err := namesValidation.Validate(this.Names.Get()); err != nil {
			errs = append(errs, errNamesFn("%w", err))
		}

		for i, nameRange := range this.Names.Get() {
			if err := nameRange.Validate(); err != nil {
				errs = append(errs, errNamesFn("[%d] %w", i, err))
			}
		}
	}

	if this.Dates.Defined() {
		if err := datesValidation.Validate(this.Dates.Get()); err != nil {
			errs = append(errs, errDatesFn("%w", err))
		}

		for i, date := range this.Dates.Get() {
			if err := date.Validate(); err != nil {
				errs = append(errs, errDatesFn("[%d] %w", i, err))
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Person) MarshalJSON() ([]byte, error) {
	type alias Person
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Person.
// A JSON null leaves the Person unchanged.
func (this *Person) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Person
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	person := Person(decoded)

	if err := person.Validate(); err != nil {
		return err
	}

	*this = person
	return nil
}

// New returns a validated Person with a new ID. A nil or empty names or dates
// slice is treated as not present.
func New(names []name.NameRange, dates []time.NamedDate) (Person, error) {
	person := Person{
		Id:    id.New(),
		Names: optioner.OfSlice(names),
		Dates: optioner.OfSlice(dates),
	}

	if err := person.Validate(); err != nil {
		return Person{}, err
	}

	return person, nil
}

// MustNew is like New but panics if the Person is invalid.
func MustNew(names []name.NameRange, dates []time.NamedDate) Person {
	person, err := New(names, dates)

	if err != nil {
		panic(err)
	}

	return person
}
