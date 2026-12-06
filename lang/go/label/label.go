// Package label implements the Label data type.
//
// Source of truth: domain-model/label/label.md
package label

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// Label is a user defined label for a document.
//
// The first of the Acronyms is the label's primary acronym.
type Label struct {
	Id          id.ID                     `json:"id"`
	Name        string                    `json:"name"`
	Acronyms    optioner.Option[[]string] `json:"acronyms,omitzero"`
	Description optioner.Option[string]   `json:"description,omitzero"`
}

// MarshalJSON implements json.Marshaler.
func (this Label) MarshalJSON() ([]byte, error) {
	type alias Label
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded Label.
// A JSON null leaves the Label unchanged.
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

// New returns a validated Label with a new ID.
// A nil or empty acronyms slice, or an empty description, is treated as not
// present.
func New(name string, acronyms []string, description string) (Label, error) {
	label := Label{
		Id:          id.New(),
		Name:        name,
		Acronyms:    optioner.OfSlice(acronyms),
		Description: optioner.OfZero(description),
	}

	if err := label.Validate(); err != nil {
		return Label{}, err
	}

	return label, nil
}

// MustNew is like New but panics if the Label is invalid.
func MustNew(name string, acronyms []string, description string) Label {
	label, err := New(name, acronyms, description)

	if err != nil {
		panic(err)
	}

	return label
}
