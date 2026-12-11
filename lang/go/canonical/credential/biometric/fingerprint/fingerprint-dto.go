package fingerprint

// Source of truth: canonical-entities/docs/credential/biometric/fingerprint.md,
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

// FingerprintDto is the data transfer object for Fingerprint. Person and Labels
// hold the IDs of the person.Person and label.Label records instead of the
// records.
type FingerprintDto struct {
	Id          id.ID                                    `json:"id"`
	Template    string                                   `json:"template"`
	Person      optioner.Option[id.ID]                   `json:"person,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]id.ID]                 `json:"labels,omitzero"`
}

// Validate applies the Fingerprint rules, with Person and Labels checked as IDs.
func (this FingerprintDto) Validate() error {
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
func (this FingerprintDto) MarshalJSON() ([]byte, error) {
	type alias FingerprintDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// FingerprintDto. The receiver is unchanged on error or JSON null.
func (this *FingerprintDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias FingerprintDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := FingerprintDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel resolves Person and Labels and returns the validated Fingerprint. A
// resolver is only called when its field is present, so it may be nil
// otherwise. Every resolution failure is reported and wraps resolve.ErrResolve.
func (this FingerprintDto) ToModel(
	people resolve.Resolver[id.ID, person.Person],
	labels resolve.Resolver[id.ID, label.Label],
) (Fingerprint, error) {
	if err := this.Validate(); err != nil {
		return Fingerprint{}, err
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
		return Fingerprint{}, err
	}

	value := Fingerprint{
		Id:          this.Id,
		Template:    this.Template,
		Person:      personValue,
		Description: this.Description,
		Labels:      resolvedLabels,
	}

	if err := value.Validate(); err != nil {
		return Fingerprint{}, err
	}

	return value, nil
}

// ToDto returns the FingerprintDto for this Fingerprint.
func (this Fingerprint) ToDto() FingerprintDto {
	return FingerprintDto{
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
