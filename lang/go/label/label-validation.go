package label

import (
	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	nameValidation        = validation.String[string]("name").Min(1).Max(20)
	acronymValidation     = validation.String[string]("").Min(2).Max(10)
	acronymsValidation    = validation.Slice[string]("acronyms").Min(1).Each(acronymValidation)
	descriptionValidation = validation.String[string]("description").Min(1).Max(250)

	// ErrInvalid is wrapped by every Label validation error.
	ErrInvalid     = errorer.New("invalid label")
	ErrId          = id.ErrInvalid
	ErrName        = errorer.New("name")
	ErrAcronym     = errorer.New("acronym")
	ErrAcronyms    = errorer.New("acronyms")
	ErrDescription = errorer.New("description")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errAcronymsFn    = errorer.Func(ErrInvalid, ErrAcronyms)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalid and the field's sentinel (ErrName, etc.).
// Lengths are counted in characters (runes), not bytes.
func (this Label) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := nameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Acronyms.Defined() {
		if err := acronymsValidation.Validate(this.Acronyms.Get()); err != nil {
			errs = append(errs, errAcronymsFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := descriptionValidation.Validate(this.Description.Get()); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}
