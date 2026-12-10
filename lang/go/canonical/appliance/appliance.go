// Package appliance implements the Appliance and AppliancePart entities.
//
// Source of truth: canonical-entities/docs/appliance/appliance.md
package appliance

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	applianceNameValidation  = validation.String[string]("name").Min(1).Max(100)
	applianceModelValidation = validation.String[string]("model").Min(1).Max(50)

	// ErrInvalidAppliance is wrapped by every Appliance validation error.
	ErrInvalidAppliance = errorer.New("invalid appliance")
	ErrName             = errorer.New("name")
	ErrModel            = errorer.New("model")
	ErrDescription      = errorer.New("description")

	errApplianceIdFn    = errorer.Func(ErrInvalidAppliance, id.ErrInvalid)
	errApplianceNameFn  = errorer.Func(ErrInvalidAppliance, ErrName)
	errApplianceModelFn = errorer.Func(ErrInvalidAppliance, ErrModel)
)

// Appliance is a machine for household or commercial work, such as a
// dishwasher or a stove.
type Appliance struct {
	Id    id.ID                   `json:"id"`
	Name  string                  `json:"name"`
	Model optioner.Option[string] `json:"model,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidAppliance and the field's sentinel.
func (this Appliance) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errApplianceIdFn("%w", err))
	}

	if err := applianceNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errApplianceNameFn("%w", err))
	}

	if this.Model.Defined() {
		if err := applianceModelValidation.Validate(this.Model.Get()); err != nil {
			errs = append(errs, errApplianceModelFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Appliance) MarshalJSON() ([]byte, error) {
	type alias Appliance
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Appliance. The receiver is unchanged on error or JSON null.
func (this *Appliance) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Appliance
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	appliance := Appliance(decoded)

	if err := appliance.Validate(); err != nil {
		return err
	}

	*this = appliance
	return nil
}

// New returns a validated Appliance with a new ID. An empty model is treated
// as not present.
func New(name, model string) (Appliance, error) {
	appliance := Appliance{
		Id:    id.Random(),
		Name:  name,
		Model: optioner.OfZero(model),
	}

	if err := appliance.Validate(); err != nil {
		return Appliance{}, err
	}

	return appliance, nil
}

// MustNew is like New but panics if the Appliance is invalid.
func MustNew(name, model string) Appliance {
	appliance, err := New(name, model)

	if err != nil {
		panic(err)
	}

	return appliance
}

// AppliancePart is a replacement or consumable part for an appliance, such as
// a filter or a belt.
type AppliancePart struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

var (
	partNameValidation = validation.String[string]("name").Min(1).Max(100)

	// ErrInvalidAppliancePart is wrapped by every AppliancePart validation
	// error.
	ErrInvalidAppliancePart = errorer.New("invalid appliance part")

	errPartIdFn          = errorer.Func(ErrInvalidAppliancePart, id.ErrInvalid)
	errPartNameFn        = errorer.Func(ErrInvalidAppliancePart, ErrName)
	errPartDescriptionFn = errorer.Func(ErrInvalidAppliancePart, ErrDescription)
)

// Validate checks every field and returns all failures joined together.
func (this AppliancePart) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errPartIdFn("%w", err))
	}

	if err := partNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errPartNameFn("%w", err))
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errPartDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this AppliancePart) MarshalJSON() ([]byte, error) {
	type alias AppliancePart
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AppliancePart.
func (this *AppliancePart) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AppliancePart
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	part := AppliancePart(decoded)

	if err := part.Validate(); err != nil {
		return err
	}

	*this = part
	return nil
}

// NewAppliancePart returns a validated AppliancePart with a new ID. An empty
// description is treated as not present.
func NewAppliancePart(name, desc string) (AppliancePart, error) {
	part := AppliancePart{
		Id:          id.Random(),
		Name:        name,
		Description: optioner.OfZero(description.Description(desc)),
	}

	if err := part.Validate(); err != nil {
		return AppliancePart{}, err
	}

	return part, nil
}

// MustNewAppliancePart is like NewAppliancePart but panics if the part is
// invalid.
func MustNewAppliancePart(name, desc string) AppliancePart {
	part, err := NewAppliancePart(name, desc)

	if err != nil {
		panic(err)
	}

	return part
}
