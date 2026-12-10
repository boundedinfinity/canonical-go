// Package business implements the Business entity.
//
// Source of truth: canonical-entities/docs/business/business.md
package business

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	nameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalid is wrapped by every Business validation error.
	ErrInvalid     = errorer.New("invalid business")
	ErrName        = errorer.New("name")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// Business is an organization that provides goods or services, such as a shop
// or a company, identified by its name.
type Business struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel.
func (this Business) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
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
func (this Business) MarshalJSON() ([]byte, error) {
	type alias Business
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Business. The receiver is unchanged on error or JSON null.
func (this *Business) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Business
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	business := Business(decoded)

	if err := business.Validate(); err != nil {
		return err
	}

	*this = business
	return nil
}

// New returns a validated Business with a new ID. An empty description is
// treated as not present.
func New(name, desc string) (Business, error) {
	business := Business{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(desc)),
	}

	if err := business.Validate(); err != nil {
		return Business{}, err
	}

	return business, nil
}

// MustNew is like New but panics if the Business is invalid.
func MustNew(name, desc string) Business {
	business, err := New(name, desc)

	if err != nil {
		panic(err)
	}

	return business
}
