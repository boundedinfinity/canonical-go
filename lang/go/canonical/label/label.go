// Package label implements the Label and LabelGroup entities.
//
// Source of truth: canonical-entities/docs/label/label.md
package label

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
	labelNameValidation        = validation.String[string]("name").Min(1).Max(20)
	labelAcronymValidation     = validation.String[string]("acronym").Min(2).Max(10)
	labelAcronymsValidation    = validation.Slice[string]("acronyms").Min(1).Each(labelAcronymValidation)
	labelDescriptionValidation = validation.String[string]("description").Min(1).Max(120)

	// ErrInvalid is wrapped by every Label validation error.
	ErrInvalid = errorer.New("invalid label")
	ErrId      = id.ErrInvalid

	// ErrName is shared by Label and LabelGroup.
	ErrName        = errorer.New("name")
	ErrAcronyms    = errorer.New("acronyms")
	ErrAcronym     = errorer.New("acronym")
	ErrDescription = errorer.New("description")
	ErrLabels      = errorer.New("labels")

	errIdFn          = errorer.Func(ErrInvalid, id.ErrInvalid)
	errNameFn        = errorer.Func(ErrInvalid, ErrName)
	errAcronymsFn    = errorer.Func(ErrInvalid, ErrAcronyms)
	errDescriptionFn = errorer.Func(ErrInvalid, ErrDescription)
)

// Label is a user-supplied label that categorizes a record, such as "Customer"
// or "Primary". It has no fixed set; callers create the labels they need.
type Label struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Acronyms    optioner.Option[[]string]                `json:"acronyms,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate checks every field and returns all failures joined together. Each
// failure wraps ErrInvalid and the field's sentinel. Acronyms must be unique.
func (this Label) Validate() error {
	var errs []error

	if err := this.Id.Validate(); err != nil {
		errs = append(errs, errIdFn("%w", err))
	}

	if err := labelNameValidation.Validate(this.Name); err != nil {
		errs = append(errs, errNameFn("%w", err))
	}

	if this.Acronyms.Defined() {
		acronyms := this.Acronyms.Get()

		if err := labelAcronymsValidation.Validate(acronyms); err != nil {
			errs = append(errs, errAcronymsFn("%w", err))
		}

		seen := map[string]int{}

		for i, acronym := range acronyms {
			if j, ok := seen[acronym]; ok {
				errs = append(errs, errAcronymsFn("[%d] %q repeats [%d]", i, acronym, j))
			} else {
				seen[acronym] = i
			}
		}
	}

	if this.Description.Defined() {
		if err := this.Description.Get().Validate(); err != nil {
			errs = append(errs, errDescriptionFn("%w", err))
		}
	}

	return errorer.Join(errs...)
}

// MarshalJSON implements json.Marshaler.
func (this Label) MarshalJSON() ([]byte, error) {
	type alias Label
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Label.
// The receiver is unchanged on error or JSON null.
func (this *Label) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias Label
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	label := Label(decoded)

	if err := label.Validate(); err != nil {
		return err
	}

	*this = label
	return nil
}

// New returns a validated Label with a new ID. The description is trimmed, and
// an empty one is treated as not present.
func New(name string, acronyms []string, desc string) (Label, error) {
	label := Label{
		Id:          id.Random(),
		Name:        name,
		Acronyms:    optioner.OfSlice(acronyms),
		Description: optioner.OfZero(description.Description(strings.TrimSpace(desc))),
	}

	if err := label.Validate(); err != nil {
		return Label{}, err
	}

	return label, nil
}

// MustNew is like New but panics if the Label is invalid.
func MustNew(name string, acronyms []string, desc string) Label {
	label, err := New(name, acronyms, desc)

	if err != nil {
		panic(err)
	}

	return label
}
