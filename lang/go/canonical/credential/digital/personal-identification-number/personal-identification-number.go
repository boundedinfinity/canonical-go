// Package personal_identification_number implements the Personal Identification
// Number entity.
//
// Source of truth: canonical-entities/docs/credential/digital/personal-identification-number.md
package personal_identification_number

import (
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// codePattern is the spec's validation rule for Code. The code is a secret, so
// no failure message ever repeats it.
var codePattern = regexp.MustCompile(`^[0-9]{4,12}$`)

var (
	codeValidation = validation.String[string]("code").Add(func(value string) error {
		if !codePattern.MatchString(value) {
			return fmt.Errorf("does not match %s", codePattern.String())
		}

		return nil
	})

	// ErrInvalid is wrapped by every PersonalIdentificationNumber validation
	// error.
	ErrInvalid = errorer.New("invalid personal identification number")
	// ErrId aliases id.ErrInvalid.
	ErrId          = id.ErrInvalid
	ErrCode        = errorer.New("code")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errCodeFn        = errorer.Func(ErrInvalid, ErrCode)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// PersonalIdentificationNumber is a short numeric code that unlocks a card or
// signs in to an account, e.g. a bank card PIN.
type PersonalIdentificationNumber struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this PersonalIdentificationNumber) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := codeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errCodeFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this PersonalIdentificationNumber) MarshalJSON() ([]byte, error) {
	type alias PersonalIdentificationNumber
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// PersonalIdentificationNumber. The receiver is unchanged on error or JSON null.
func (this *PersonalIdentificationNumber) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias PersonalIdentificationNumber

	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := PersonalIdentificationNumber(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated PersonalIdentificationNumber with a new ID. An empty
// description is treated as not present.
func New(code string, desc string) (PersonalIdentificationNumber, error) {
	return Create(id.Random(), code, desc)
}

// Create returns a validated PersonalIdentificationNumber with the given ID.
func Create(identifier id.ID, code string, desc string) (PersonalIdentificationNumber, error) {
	value := PersonalIdentificationNumber{
		Id:          identifier,
		Code:        strings.TrimSpace(code),
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return PersonalIdentificationNumber{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the PersonalIdentificationNumber is invalid.
func MustNew(code string, desc string) PersonalIdentificationNumber {
	value, err := New(code, desc)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the PersonalIdentificationNumber is
// invalid.
func MustCreate(identifier id.ID, code string, desc string) PersonalIdentificationNumber {
	value, err := Create(identifier, code, desc)

	if err != nil {
		panic(err)
	}

	return value
}
