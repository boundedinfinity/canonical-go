package time

// Source of truth: domain-model/measurement/time/named-date.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	namedDateNameValidation         = validation.String[string]("name").Min(1).Max(100)
	namedDateAbbreviationValidation = validation.String[string]("abbreviation").Min(2).Max(10)

	// ErrInvalidNamedDate is wrapped by every NamedDate validation error. The
	// field sentinels ErrName and ErrAbbreviation are shared with TimeZone.
	ErrInvalidNamedDate = errorer.New("invalid named date")
	ErrId               = id.ErrInvalid
	ErrDate             = errorer.New("date")

	errNamedDateIdFn           = errorer.Func(ErrInvalidNamedDate, id.ErrInvalid)
	errNamedDateNameFn         = errorer.Func(ErrInvalidNamedDate, ErrName)
	errNamedDateAbbreviationFn = errorer.Func(ErrInvalidNamedDate, ErrAbbreviation)
	errNamedDateDateFn         = errorer.Func(ErrInvalidNamedDate, ErrDate)
)

// NamedDate is a date with a name, e.g. a birthday, a holiday, or a deadline.
type NamedDate struct {
	Id           id.ID                   `json:"id"`
	Name         string                  `json:"name"`
	Abbreviation optioner.Option[string] `json:"abbreviation,omitzero"`
	Date         Date                    `json:"date"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidNamedDate and the field's sentinel (ErrId,
// ErrName, ErrAbbreviation, or ErrDate), plus the field's own error. Lengths are counted in
// characters (runes), not bytes.
func (this NamedDate) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errNamedDateIdFn("%w", err))
	}

	if err := namedDateNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNamedDateNameFn("%w", err))
	}

	if this.Abbreviation.Defined() {
		if err := namedDateAbbreviationValidation.Validate(this.Abbreviation.Get()); err != nil {
			errs = append(errs, errNamedDateAbbreviationFn("%w", err))
		}
	}

	if err := this.Date.Validate(); err != nil {
		errs = append(errs, errNamedDateDateFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NamedDate) MarshalJSON() ([]byte, error) {
	type alias NamedDate
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NamedDate. A JSON null leaves the NamedDate unchanged.
func (this *NamedDate) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NamedDate
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	namedDate := NamedDate(decoded)

	if err := namedDate.Validate(); err != nil {
		return err
	}

	*this = namedDate
	return nil
}

// NewNamedDate returns a validated NamedDate with a new ID. An empty
// abbreviation is treated as not present.
func NewNamedDate(name, abbreviation string, date Date) (NamedDate, error) {
	namedDate := NamedDate{
		Id:           id.New(),
		Name:         name,
		Abbreviation: optioner.OfZero(abbreviation),
		Date:         date,
	}

	if err := namedDate.Validate(); err != nil {
		return NamedDate{}, err
	}

	return namedDate, nil
}

// MustNewNamedDate is like NewNamedDate but panics if the NamedDate is
// invalid.
func MustNewNamedDate(name, abbreviation string, date Date) NamedDate {
	namedDate, err := NewNamedDate(name, abbreviation, date)

	if err != nil {
		panic(err)
	}

	return namedDate
}
