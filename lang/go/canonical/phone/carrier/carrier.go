// Package carrier implements the Carrier entity.
//
// Source of truth: canonical-entities/docs/phone/carrier/carrier.md
package carrier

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
	carrierNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalid is wrapped by every Carrier validation error.
	ErrInvalid = errorer.New("invalid carrier")
	ErrId      = id.ErrInvalid

	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// Carrier is a company that provides mobile phone service, such as Vodafone or
// T-Mobile.
type Carrier struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Lengths are counted in
// characters (runes), not bytes.
func (this Carrier) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := carrierNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Carrier) MarshalJSON() ([]byte, error) {
	type alias Carrier
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Carrier.
// The receiver is unchanged on error or JSON null.
func (this *Carrier) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Carrier
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	carrier := Carrier(decoded)

	if err := carrier.Validate(); err != nil {
		return err
	}

	*this = carrier
	return nil
}

// NewCarrier returns a validated Carrier with a new ID. The description is
// trimmed, and an empty one is treated as not present.
func NewCarrier(name, desc string) (Carrier, error) {
	carrier := Carrier{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := carrier.Validate(); err != nil {
		return Carrier{}, err
	}

	return carrier, nil
}

// MustNewCarrier is like NewCarrier but panics if the Carrier is invalid.
func MustNewCarrier(name, desc string) Carrier {
	carrier, err := NewCarrier(name, desc)

	if err != nil {
		panic(err)
	}

	return carrier
}
