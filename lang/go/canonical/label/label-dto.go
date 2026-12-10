package label

// Source of truth: canonical-entities/docs/label/label.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/canonical-go/lang/go/canonical/util/description"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// LabelDto is the data transfer object for Label. A Label refers to no other
// entity, so the DTO has the same fields, and its Validate reuses the model's.
type LabelDto struct {
	Id          id.ID                                    `json:"id"`
	Name        string                                   `json:"name"`
	Acronyms    optioner.Option[[]string]                `json:"acronyms,omitzero"`
	Description optioner.Option[description.Description] `json:"description,omitzero"`
}

// Validate applies the Label rules.
func (this LabelDto) Validate() error {
	return Label(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this LabelDto) MarshalJSON() ([]byte, error) {
	type alias LabelDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LabelDto. The receiver is unchanged on error or JSON null.
func (this *LabelDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LabelDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := LabelDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated Label for this LabelDto.
func (this LabelDto) ToModel() (Label, error) {
	label := Label(this)

	if err := label.Validate(); err != nil {
		return Label{}, err
	}

	return label, nil
}

// ToDto returns the LabelDto for this Label.
func (this Label) ToDto() LabelDto {
	return LabelDto(this)
}
