// Package iso_8559_1 implements the ISO 8559-1 body measurement entity.
//
// Source of truth: canonical-entities/docs/specifications/iso/iso-8559-1.md
package iso_8559_1

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation = validation.String[string]("name").Min(1).Max(50)

	// ErrInvalid is wrapped by every ISO85591 validation error.
	ErrInvalid     = errorer.New("invalid iso 8559-1")
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// ISO85591 is one body measurement defined by ISO 8559-1, such as waist girth or
// inside leg length, with how it is taken.
type ISO85591 struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Name
// must be one of the measurement names in iso-8559-1.json.
func (this ISO85591) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	} else if !iso85591Names[this.Name] {
		errs = append(errs, errNameFn("%q is not a name in iso-8559-1.json", this.Name))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this ISO85591) MarshalJSON() ([]byte, error) {
	type alias ISO85591
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO85591. The receiver is unchanged on error or JSON null.
func (this *ISO85591) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO85591
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	measurement := ISO85591(decoded)

	if err := measurement.Validate(); err != nil {
		return err
	}

	*this = measurement
	return nil
}
