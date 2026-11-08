package person

// Source of truth: domain-model/person/ethnicity.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	ethnicityNameValidation = validation.String[string]("name").Min(3).Max(49)

	// ErrInvalidEthnicity is wrapped by every Ethnicity validation error. The
	// field sentinel ErrId is shared with Person.
	ErrInvalidEthnicity = errorer.New("invalid ethnicity")
	ErrName             = errorer.New("name")

	errEthnicityIdFn   = errorer.Func(ErrInvalidEthnicity, id.ErrInvalid)
	errEthnicityNameFn = errorer.Func(ErrInvalidEthnicity, ErrName)
)

// Ethnicity is an ethnicity.
type Ethnicity struct {
	Id   id.ID  `json:"id"`
	Name string `json:"name"`
}

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidEthnicity and the field's sentinel (ErrId or
// ErrName). Lengths are counted in characters (runes), not bytes.
func (this Ethnicity) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errEthnicityIdFn("%w", err))
	}

	if err := ethnicityNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errEthnicityNameFn("%w", err))
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Ethnicity) MarshalJSON() ([]byte, error) {
	type alias Ethnicity
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Ethnicity. A JSON null leaves the Ethnicity unchanged.
func (this *Ethnicity) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Ethnicity
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	ethnicity := Ethnicity(decoded)

	if err := ethnicity.Validate(); err != nil {
		return err
	}

	*this = ethnicity
	return nil
}

// NewEthnicity returns a validated Ethnicity with a new ID.
func NewEthnicity(name string) (Ethnicity, error) {
	ethnicity := Ethnicity{
		Id:   id.New(),
		Name: name,
	}

	if err := ethnicity.Validate(); err != nil {
		return Ethnicity{}, err
	}

	return ethnicity, nil
}

// MustNewEthnicity is like NewEthnicity but panics if the Ethnicity is
// invalid.
func MustNewEthnicity(name string) Ethnicity {
	ethnicity, err := NewEthnicity(name)

	if err != nil {
		panic(err)
	}

	return ethnicity
}
