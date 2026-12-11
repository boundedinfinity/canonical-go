package name

// Source of truth: canonical-entities/docs/person/name/name.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person/affix"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	prefixIdValidation = validation.Slice[id.ID]("prefixes").Min(1)
	suffixIdValidation = validation.Slice[id.ID]("suffixes").Min(1)
	labelIdValidation  = validation.Slice[id.ID]("labels").Min(1)
)

// NameDto is the data transfer object for Name. Prefixes, Suffixes and Labels
// hold the IDs of the affix.Prefix, affix.Suffix and label.Label records
// instead of the records.
type NameDto struct {
	Id          id.ID                     `json:"id"`
	Prefixes    optioner.Option[[]id.ID]  `json:"prefixes,omitzero"`
	GivenName   optioner.Option[string]   `json:"given-name,omitzero"`
	MiddleNames optioner.Option[[]string] `json:"middle-names,omitzero"`
	FamilyName  optioner.Option[string]   `json:"family-name,omitzero"`
	Suffixes    optioner.Option[[]id.ID]  `json:"suffixes,omitzero"`
	Labels      optioner.Option[[]id.ID]  `json:"labels,omitzero"`
}

// Validate applies the Name rules, with Prefixes, Suffixes and Labels checked
// as IDs. Each failure wraps ErrInvalid and the field's sentinel.
func (this NameDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if this.GivenName.Empty() && this.FamilyName.Empty() {
		errs = append(errs, errRequiredFn(""))
	}

	if this.GivenName.Defined() {
		if err := givenNameValidation.Validate(this.GivenName.Get()); err != nil {
			errs = append(errs, errGivenNameFn("%w", err))
		}
	}

	if this.MiddleNames.Defined() {
		if err := middleNamesValidation.Validate(this.MiddleNames.Get()); err != nil {
			errs = append(errs, errMiddleNamesFn("%w", err))
		}
	}

	if this.FamilyName.Defined() {
		if err := familyNameValidation.Validate(this.FamilyName.Get()); err != nil {
			errs = append(errs, errFamilyNameFn("%w", err))
		}
	}

	if this.Prefixes.Defined() {
		if err := prefixIdValidation.Validate(this.Prefixes.Get()); err != nil {
			errs = append(errs, errPrefixesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, prefixId := range this.Prefixes.Get() {
			if err := prefixId.Validate(); err != nil {
				errs = append(errs, errPrefixesFn("[%d] %w", i, err))
			}

			if j, ok := seen[prefixId]; ok {
				errs = append(errs, errPrefixesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[prefixId] = i
			}
		}
	}

	if this.Suffixes.Defined() {
		if err := suffixIdValidation.Validate(this.Suffixes.Get()); err != nil {
			errs = append(errs, errSuffixesFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, suffixId := range this.Suffixes.Get() {
			if err := suffixId.Validate(); err != nil {
				errs = append(errs, errSuffixesFn("[%d] %w", i, err))
			}

			if j, ok := seen[suffixId]; ok {
				errs = append(errs, errSuffixesFn("[%d] repeats [%d]", i, j))
			} else {
				seen[suffixId] = i
			}
		}
	}

	if this.Labels.Defined() {
		if err := labelIdValidation.Validate(this.Labels.Get()); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range this.Labels.Get() {
			if err := labelId.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[labelId]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[labelId] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this NameDto) MarshalJSON() ([]byte, error) {
	type alias NameDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded NameDto.
// The receiver is unchanged on error or JSON null.
func (this *NameDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias NameDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := NameDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Prefixes, Suffixes and Labels and returns the validated
// Name. Every resolution failure is reported and wraps resolve.ErrResolve.
// A resolver is only called when its field is present, so it may be nil
// otherwise.
func (this NameDto) ToModel(
	prefixes resolve.Resolver[id.ID, affix.Prefix],
	suffixes resolve.Resolver[id.ID, affix.Suffix],
	labels resolve.Resolver[id.ID, label.Label],
) (Name, error) {
	if err := this.Validate(); err != nil {
		return Name{}, err
	}

	var errs []error

	resolvedPrefixes, err := resolve.OptionAll(prefixes, this.Prefixes)

	if err != nil {
		errs = append(errs, fmt.Errorf("prefixes %w", err))
	}

	resolvedSuffixes, err := resolve.OptionAll(suffixes, this.Suffixes)

	if err != nil {
		errs = append(errs, fmt.Errorf("suffixes %w", err))
	}

	resolvedLabels, err := resolve.OptionAll(labels, this.Labels)

	if err != nil {
		errs = append(errs, fmt.Errorf("labels %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Name{}, err
	}

	name := Name{
		Id:          this.Id,
		Prefixes:    resolvedPrefixes,
		GivenName:   this.GivenName,
		MiddleNames: this.MiddleNames,
		FamilyName:  this.FamilyName,
		Suffixes:    resolvedSuffixes,
		Labels:      resolvedLabels,
	}

	if err := name.Validate(); err != nil {
		return Name{}, err
	}

	return name, nil
}

// ToDto returns the NameDto for this Name.
func (this Name) ToDto() NameDto {
	return NameDto{
		Id:          this.Id,
		Prefixes:    optioner.Map(this.Prefixes, prefixIds),
		GivenName:   this.GivenName,
		MiddleNames: this.MiddleNames,
		FamilyName:  this.FamilyName,
		Suffixes:    optioner.Map(this.Suffixes, suffixIds),
		Labels:      optioner.Map(this.Labels, labelIds),
	}
}

func prefixIds(prefixes []affix.Prefix) []id.ID {
	ids := make([]id.ID, len(prefixes))

	for i, prefix := range prefixes {
		ids[i] = prefix.Id
	}

	return ids
}

func suffixIds(suffixes []affix.Suffix) []id.ID {
	ids := make([]id.ID, len(suffixes))

	for i, suffix := range suffixes {
		ids[i] = suffix.Id
	}

	return ids
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}
