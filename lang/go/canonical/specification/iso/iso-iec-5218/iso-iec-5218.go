// Package iso_iec_5218 implements the ISOIEC5218 data type.
//
// Source of truth: canonical-entities/docs/specifications/iso/iso-iec-5218.md
package iso_iec_5218

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	isoIEC5218CodeValidation = validation.String[string]("code").OneOf("0", "1", "2", "9")
	isoIEC5218NameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalidISOIEC5218 is wrapped by every ISOIEC5218 validation error.
	ErrInvalidISOIEC5218 = errorer.New("invalid iso/iec 5218")

	// Field sentinels shared by the model and its DTO.
	ErrId          = id.ErrInvalid
	ErrCode        = errorer.New("code")
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errISOIEC5218IdFn          = errorer.Func(ErrInvalidISOIEC5218, ErrId)
	errISOIEC5218CodeFn        = errorer.Func(ErrInvalidISOIEC5218, ErrCode)
	errISOIEC5218NameFn        = errorer.Func(ErrInvalidISOIEC5218, ErrName)
	errISOIEC5218DescriptionFn = errorer.Func(ErrInvalidISOIEC5218, ErrDescription)
)

// ISOIEC5218 is a code for a person's sex from the ISO/IEC 5218 standard, used
// in records and data exchange. Name must be the English name that
// iso-iec-5218.json gives for Code.
type ISOIEC5218 struct {
	Id          id.ID                                    `json:"id"`
	Code        string                                   `json:"code"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidISOIEC5218 and the field's sentinel (ErrCode,
// ErrName, ...). Code must be one of the codes in the data file, and Name must
// equal the name it gives for that code.
func (this ISOIEC5218) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errISOIEC5218IdFn("%w", err))
	}

	if err := isoIEC5218CodeValidation.Validate(this.Code); err != nil {
		errs = append(errs, errISOIEC5218CodeFn("%w", err))
	} else if entry, ok := isoIEC5218ByCode[this.Code]; !ok {
		errs = append(errs, errISOIEC5218CodeFn("%q is not a code in iso-iec-5218.json", this.Code))
	} else if entry.Name != this.Name {
		errs = append(errs, errISOIEC5218NameFn("%q: must be %q, the name of %q in iso-iec-5218.json", this.Name, entry.Name, this.Code))
	}

	if err := isoIEC5218NameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errISOIEC5218NameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errISOIEC5218DescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISOIEC5218) MarshalJSON() ([]byte, error) {
	type alias ISOIEC5218
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISOIEC5218. The receiver is unchanged on error or JSON null.
func (this *ISOIEC5218) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISOIEC5218
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := ISOIEC5218(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// NewISOIEC5218 returns a validated ISOIEC5218 with a new ID. The description
// is trimmed, and an empty one is treated as not present.
func NewISOIEC5218(code, name, desc string) (ISOIEC5218, error) {
	value := ISOIEC5218{
		Id:          id.Random(),
		Code:        code,
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := value.Validate(); err != nil {
		return ISOIEC5218{}, err
	}

	return value, nil
}

// MustNewISOIEC5218 is like NewISOIEC5218 but panics if the ISOIEC5218 is
// invalid.
func MustNewISOIEC5218(code, name, desc string) ISOIEC5218 {
	value, err := NewISOIEC5218(code, name, desc)

	if err != nil {
		panic(err)
	}

	return value
}
