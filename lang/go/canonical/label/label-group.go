package label

// Source of truth: canonical-entities/docs/label/label_group.md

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
	groupNameValidation     = validation.String[string]("name").Min(1).Max(20)
	groupAcronymValidation  = validation.String[string]("acronym").Min(2).Max(10)
	groupAcronymsValidation = validation.Slice[string]("acronyms").Min(1).Each(groupAcronymValidation)
	groupLabelsValidation   = validation.Slice[Label]("labels").Min(1)

	// ErrInvalidLabelGroup is wrapped by every LabelGroup validation error.
	ErrInvalidLabelGroup = errorer.New("invalid label group")

	errGroupIdFn          = errorer.Func(ErrInvalidLabelGroup, id.ErrInvalid)
	errGroupNameFn        = errorer.Func(ErrInvalidLabelGroup, ErrName)
	errGroupAcronymsFn    = errorer.Func(ErrInvalidLabelGroup, ErrAcronyms)
	errGroupDescriptionFn = errorer.Func(ErrInvalidLabelGroup, ErrDescription)
	errGroupLabelsFn      = errorer.Func(ErrInvalidLabelGroup, ErrLabels)
)

// LabelGroup is a user-defined, named group of Labels, used to organize related
// labels together. A label can belong to more than one group; the group doesn't
// own its labels.
type LabelGroup struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Acronyms    optioner.Option[[]string]                `json:"acronyms,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]Label]                 `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalidLabelGroup and the field's sentinel. Acronyms must be
// unique, and so must the Labels by ID.
func (this LabelGroup) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errGroupIdFn("%w", err))
	}

	if err := groupNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errGroupNameFn("%w", err))
	}

	if this.Acronyms.Defined() {
		acronyms := this.Acronyms.Get()

		if err := groupAcronymsValidation.Validate(acronyms); err != nil {
			errs = append(errs, errGroupAcronymsFn("%w", err))
		}

		seen := map[string]int{}

		for i, acronym := range acronyms {
			if j, ok := seen[acronym]; ok {
				errs = append(errs, errGroupAcronymsFn("[%d] %q repeats [%d]", i, acronym, j))
			} else {
				seen[acronym] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errGroupDescriptionFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		labels := this.Labels.Get()

		if err := groupLabelsValidation.Validate(labels); err != nil {
			errs = append(errs, errGroupLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, label := range labels {
			if err := label.Validate(); err != nil {
				errs = append(errs, errGroupLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[label.Id]; ok {
				errs = append(errs, errGroupLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[label.Id] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this LabelGroup) MarshalJSON() ([]byte, error) {
	type alias LabelGroup
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LabelGroup. The receiver is unchanged on error or JSON null.
func (this *LabelGroup) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LabelGroup
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	group := LabelGroup(decoded)

	if err := group.Validate(); err != nil {
		return err
	}

	*this = group
	return nil
}

// NewLabelGroup returns a validated LabelGroup with a new ID. The description
// is trimmed, and an empty one is treated as not present.
func NewLabelGroup(name string, acronyms []string, desc string, labels []Label) (LabelGroup, error) {
	group := LabelGroup{
		Id:          id.Random(),
		Name:        name,
		Acronyms:    optioner.OfSlice(acronyms),
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Labels:      optioner.OfSlice(labels),
	}

	if err := group.Validate(); err != nil {
		return LabelGroup{}, err
	}

	return group, nil
}

// MustNewLabelGroup is like NewLabelGroup but panics if the LabelGroup is
// invalid.
func MustNewLabelGroup(name string, acronyms []string, desc string, labels []Label) LabelGroup {
	group, err := NewLabelGroup(name, acronyms, desc, labels)

	if err != nil {
		panic(err)
	}

	return group
}
