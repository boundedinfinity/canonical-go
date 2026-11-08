package name

// Source of truth: domain-model/person/name/name-range.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/measurement/time"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	// ErrInvalidNameRange is wrapped by every NameRange validation error. The
	// field sentinel ErrId is shared with Name.
	ErrInvalidNameRange = errorer.New("invalid name range")
	ErrName             = errorer.New("name")
	ErrRange            = errorer.New("range")

	errNameRangeIdFn    = errorer.Func(ErrInvalidNameRange, id.ErrInvalid)
	errNameRangeNameFn  = errorer.Func(ErrInvalidNameRange, ErrName)
	errNameRangeRangeFn = errorer.Func(ErrInvalidNameRange, ErrRange)
)

// NameRange is a Name and the dates it was used. When Range is not present,
// the dates are not known or the name is still in use.
type NameRange struct {
	Id    id.ID                           `json:"id"`
	Name  Name                            `json:"name"`
	Range optioner.Option[time.DateRange] `json:"range,omitzero"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidNameRange and the field's sentinel (ErrId,
// ErrName, or ErrRange), plus the nested model's own errors.
func (this NameRange) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNameRangeIdFn("%w", err))
	}

	if err := this.Name.Validate(); err != nil {
		errs = append(errs, errNameRangeNameFn("%w", err))
	}

	if this.Range.Defined() {
		if err := this.Range.Get().Validate(); err != nil {
			errs = append(errs, errNameRangeRangeFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NameRange) MarshalJSON() ([]byte, error) {
	type alias NameRange
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NameRange. A JSON null leaves the NameRange unchanged.
func (this *NameRange) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameRange
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	nameRange := NameRange(decoded)

	if err := nameRange.Validate(); err != nil {
		return err
	}

	*this = nameRange
	return nil
}

// NewNameRange returns a validated NameRange with a new ID. Pass
// optioner.None for dates that are not known or a name still in use.
func NewNameRange(name Name, dates optioner.Option[time.DateRange]) (NameRange, error) {
	nameRange := NameRange{
		Id:    id.New(),
		Name:  name,
		Range: dates,
	}

	if err := nameRange.Validate(); err != nil {
		return NameRange{}, err
	}

	return nameRange, nil
}

// MustNewNameRange is like NewNameRange but panics if the NameRange is
// invalid.
func MustNewNameRange(name Name, dates optioner.Option[time.DateRange]) NameRange {
	nameRange, err := NewNameRange(name, dates)

	if err != nil {
		panic(err)
	}

	return nameRange
}
