package label

import (
	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
)

var (
	groupNameValidation        = validation.String[string]("name").Min(1).Max(20)
	groupAcronymValidation     = validation.String[string]("acronym").Min(2).Max(10)
	groupDescriptionValidation = validation.String[string]("description").Min(1).Max(250)
	groupLabelsValidation      = validation.Slice[Label]("labels").Min(1)

	// ErrInvalidLabelGroup is wrapped by every LabelGroup validation error.
	// The field sentinels (ErrId, ErrName, ErrAcronym, ErrDescription) are
	// shared with Label.
	ErrInvalidLabelGroup = errorer.New("invalid label group")
	ErrLabels            = errorer.New("labels")

	errGroupIdFn          = errorer.Func(ErrInvalidLabelGroup, id.ErrInvalid)
	errGroupNameFn        = errorer.Func(ErrInvalidLabelGroup, ErrName)
	errGroupAcronymFn     = errorer.Func(ErrInvalidLabelGroup, ErrAcronym)
	errGroupDescriptionFn = errorer.Func(ErrInvalidLabelGroup, ErrDescription)
	errGroupLabelsFn      = errorer.Func(ErrInvalidLabelGroup, ErrLabels)
)

// Validate checks every field and returns all failures joined together.
// Each failure wraps ErrInvalidLabelGroup and the field's sentinel (ErrName,
// etc.). A Label failure also wraps the Label's own errors.
// Lengths are counted in characters (runes), not bytes.
func (this LabelGroup) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errGroupIdFn("%w", err))
	}

	if err := groupNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errGroupNameFn("%w", err))
	}

	if this.Acronym.Defined() {
		if err := groupAcronymValidation.Validate(this.Acronym.Get()); err != nil {
			errs = append(errs, errGroupAcronymFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := groupDescriptionValidation.Validate(this.Description.Get()); err != nil {
			errs = append(errs, errGroupDescriptionFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		if err := groupLabelsValidation.Validate(this.Labels.Get()); err != nil {
			errs = append(errs, errGroupLabelsFn("%w", err))
		}

		for i, label := range this.Labels.Get() {
			if err := label.Validate(); err != nil {
				errs = append(errs, errGroupLabelsFn("[%d] %w", i, err))
			}
		}
	}

	return errorer.Join(errs...)
}
