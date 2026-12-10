// Package fingerprint implements the Biometric Fingerprint entity.
//
// Source of truth: canonical-entities/docs/credential/biometric/fingerprint.md
package fingerprint

import (
	"encoding/json"
	"strings"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/label"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/person"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/canonical-go/lang/go/validation"
	"github.com/boundedinfinity/go-commoner/errorer"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

var (
	templateValidation = validation.String[string]("template").Min(1)
	labelsValidation   = validation.Slice[label.Label]("labels").Min(1)

	// ErrInvalid is wrapped by every Fingerprint validation error.
	ErrInvalid     = errorer.New("invalid fingerprint")
	ErrId          = id.ErrInvalid
	ErrTemplate    = errorer.New("template")
	ErrPerson      = errorer.New("person")
	ErrDescription = errorer.New("description")
	ErrLabels      = errorer.New("labels")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errTemplateFn    = errorer.Func(ErrInvalid, ErrTemplate)
	errPersonFn      = errorer.Func(ErrInvalid, ErrPerson)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
	errLabelsFn      = errorer.Func(ErrInvalid, ErrLabels)
)

// Fingerprint is a stored fingerprint template that verifies a person's
// identity, e.g. the minutiae recorded at enrolment. The template is opaque to
// this model: its format belongs to the matching system, and it is never
// logged.
type Fingerprint struct {
	Id          id.ID                                    `json:"id"`
	Template    string                                   `json:"template"`
	Person      optioner.Option[person.Person]           `json:"person,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
	Labels      optioner.Option[[]label.Label]           `json:"labels,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. A present Labels must have
// at least 1 element and no repeated Label.
func (this Fingerprint) Validate() error {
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

		if err := labelsValidation.Validate(labels); err != nil {
			errs = append(errs, errLabelsFn("%w", err))
		}

		seen := map[id.ID]int{}

		for i, l := range labels {
			if err := l.Validate(); err != nil {
				errs = append(errs, errLabelsFn("[%d] %w", i, err))
			}

			if j, ok := seen[l.Id]; ok {
				errs = append(errs, errLabelsFn("[%d] repeats [%d]", i, j))
			} else {
				seen[l.Id] = i
			}
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Fingerprint) MarshalJSON() ([]byte, error) {
	type alias Fingerprint
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// Fingerprint. The receiver is unchanged on error or JSON null.
func (this *Fingerprint) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Fingerprint
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	value := Fingerprint(decoded)

	if err := value.Validate(); err != nil {
		return err
	}

	*this = value
	return nil
}

// New returns a validated Fingerprint with a new ID. An empty description is
// treated as not present.
func New(template string, person optioner.Option[person.Person], desc string, labels []label.Label) (Fingerprint, error) {
	return Create(id.Random(), template, person, desc, labels)
}

// Create returns a validated Fingerprint with the given ID.
func Create(identifier id.ID, template string, person optioner.Option[person.Person], desc string, labels []label.Label) (Fingerprint, error) {
	value := Fingerprint{
		Id:          identifier,
		Template:    template,
		Person:      person,
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
		Labels:      optioner.OfSlice(labels),
	}

	if err := value.Validate(); err != nil {
		return Fingerprint{}, err
	}

	return value, nil
}

// MustNew is like New but panics if the Fingerprint is invalid.
func MustNew(template string, person optioner.Option[person.Person], desc string, labels []label.Label) Fingerprint {
	value, err := New(template, person, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}

// MustCreate is like Create but panics if the Fingerprint is invalid.
func MustCreate(identifier id.ID, template string, person optioner.Option[person.Person], desc string, labels []label.Label) Fingerprint {
	value, err := Create(identifier, template, person, desc, labels)

	if err != nil {
		panic(err)
	}

	return value
}
