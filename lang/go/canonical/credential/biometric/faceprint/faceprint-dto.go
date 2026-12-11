package faceprint

// Source of truth: canonical-entities/docs/credential/biometric/faceprint.md,
// docs/global-notes/dto.md

import (
	"encoding/json"
	"fmt"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/resolve"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var labelIdValidation = validation.Slice[id.ID]("labels").Min(1)

// FaceprintDto is the data transfer object for Faceprint. Person and Labels
// hold the IDs of the person.Person and label.Label records instead of the
// records.
type FaceprintDto struct {
	Id          id.ID                                    `json:"id"`
	Template    string                                   `json:"template"`
	Person      optioner.Option[id.ID]                   `json:"person,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the Faceprint rules, with Person and Labels checked as IDs.
func (this FaceprintDto) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := templateValidation.Validate(this.Template); err != nil {
		errs = append(errs, errTemplateFn("%w", err))
	}

	if this.Person.Defined() {
		if err := this.Person.Get().Validate(); err != nil {
			errs = append(errs, errPersonFn("%w", err))
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	if this.Labels.Defined() {
		labels := this.Labels.Get()

		if err := labelIdValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, labelId := range labels {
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
func (this FaceprintDto) MarshalJSON() ([]byte, error) {
	type alias FaceprintDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// FaceprintDto. The receiver is unchanged on error or JSON null.
func (this *FaceprintDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias FaceprintDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := FaceprintDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Person and Labels and returns the validated Faceprint. A
// resolver is only called when its field is present, so it may be nil
// otherwise. Every resolution failure is reported and wraps resolve.ErrResolve.
func (this FaceprintDto) ToModel(
	people resolve.Resolver[id.ID, person.Person],
	labels resolve.Resolver[id.ID, label.Label],
) (Faceprint, error) {
	if err := this.Validate(); err != nil {
		return Faceprint{}, err
	}

	var errs []error

	personValue, err := resolve.Option(people, this.Person)

	if err != nil {
		errs = append(errs, fmt.Errorf("person %w", err))
	}

	resolvedLabels, err := resolve.OptionAll(labels, this.Labels)

	if err != nil {
		errs = append(errs, fmt.Errorf("labels %w", err))
	}

	if err := errorer.Join(errs...); err != nil {
		return Faceprint{}, err
	}

	value := Faceprint{
		Id:          this.Id,
		Template:    this.Template,
		Person:      personValue,
		Description: this.Description,
		Labels:      resolvedLabels,
	}

	if err := value.Validate(); err != nil {
		return Faceprint{}, err
	}

	return value, nil
}

// ToDto returns the FaceprintDto for this Faceprint.
func (this Faceprint) ToDto() FaceprintDto {
	return FaceprintDto{
		Id:          this.Id,
		Template:    this.Template,
		Person:      optioner.Map(this.Person, func(p person.Person) id.ID { return p.Id }),
		Description: this.Description,
		Labels:      optioner.Map(this.Labels, func(l []label.Label) []id.ID { return labelIds(l) }),
	}
}

func labelIds(labels []label.Label) []id.ID {
	ids := make([]id.ID, len(labels))

	for i, l := range labels {
		ids[i] = l.Id
	}

	return ids
}
