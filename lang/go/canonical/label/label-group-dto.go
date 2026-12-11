package label

// Source of truth: canonical-entities/docs/label/label_group.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var groupLabelIdsValidation = validation.Slice[id.ID]("labels").Min(1)

// LabelGroupDto is the data transfer object for LabelGroup. Labels holds the
// IDs of the Label records instead of the records.
type LabelGroupDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Acronyms    optioner.Option[[]string]                `json:"acronyms,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the LabelGroup rules, with Labels checked as IDs.
func (this LabelGroupDto) Validate() error {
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

		if err := groupLabelIdsValidation.Validate(labels); err != nil {
			errs = append(errs, errGroupLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range labels {
			if err := labelId.Validate(); err != nil {
				errs = append(errs, errGroupLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[labelId]; ok {
				errs = append(errs, errGroupLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[labelId] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this LabelGroupDto) MarshalJSON() ([]byte, error) {
	type alias LabelGroupDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LabelGroupDto. The receiver is unchanged on error or JSON null.
func (this *LabelGroupDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LabelGroupDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := LabelGroupDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Labels and returns the validated LabelGroup. A resolver is
// only called when Labels is present, so it may be nil otherwise.
func (this LabelGroupDto) ToModel(labels resolve.Resolver[id.ID, Label]) (LabelGroup, error) {
	if err := this.Validate(); err != nil {
		return LabelGroup{}, err
	}

	resolved, err := resolve.OptionAll(labels, this.Labels)

	if err != nil {
		return LabelGroup{}, fmt.Errorf("labels %w", err)
	}

	group := LabelGroup{
		Id:          this.Id,
		Name:        this.Name,
		Acronyms:    this.Acronyms,
		Description: this.Description,
		Labels:      resolved,
	}

	if err := group.Validate(); err != nil {
		return LabelGroup{}, err
	}

	return group, nil
}

// ToDto returns the LabelGroupDto for this LabelGroup.
func (this LabelGroup) ToDto() LabelGroupDto {
	return LabelGroupDto{
		Id:          this.Id,
		Name:        this.Name,
		Acronyms:    this.Acronyms,
		Description: this.Description,
		Labels:      optioner.Map(this.Labels, labelIds),
	}
}

func labelIds(labels []Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, label := range labels {
		ids[i] = label.Id
	}

	return ids
}
