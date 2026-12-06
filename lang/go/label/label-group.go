package label

// Source of truth: domain-model/label/label-group.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// LabelGroup is a user defined group of Labels.
type LabelGroup struct {
	Id          id.ID                    `json:"id"`
	Name        string                   `json:"name"`
	Acronym     optioner.Option[string]  `json:"acronym,omitzero"`
	Description optioner.Option[string]  `json:"description,omitzero"`
	Labels      optioner.Option[[]Label] `json:"labels,omitzero"`
}

// MarshalJSON implements json.Marshaler.
func (this LabelGroup) MarshalJSON() ([]byte, error) {
	type alias LabelGroup
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LabelGroup. A JSON null leaves the LabelGroup unchanged. An empty array
// ("labels": []) counts as present and fails validation.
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

// NewLabelGroup returns a validated LabelGroup with a new ID.
// An empty acronym or description, or a nil or empty labels slice, is treated
// as not present.
func NewLabelGroup(name, acronym, description string, labels []Label) (LabelGroup, error) {
	group := LabelGroup{
		Id:          id.New(),
		Name:        name,
		Acronym:     optioner.OfZero(acronym),
		Description: optioner.OfZero(description),
		Labels:      optioner.OfSlice(labels),
	}

	if err := group.Validate(); err != nil {
		return LabelGroup{}, err
	}

	return group, nil
}

// MustNewLabelGroup is like NewLabelGroup but panics if the LabelGroup is
// invalid.
func MustNewLabelGroup(name, acronym, description string, labels []Label) LabelGroup {
	group, err := NewLabelGroup(name, acronym, description, labels)

	if err != nil {
		panic(err)
	}

	return group
}
