package iso639

// Source of truth: canonical-entities/docs/specifications/iso/iso-639.md,
// canonical-entities/docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISO639Dto is the data transfer object for ISO639. The model refers to no
// other entity, so the DTO has the same fields and its Validate reuses the
// model's.
type ISO639Dto struct {
	Id                    id.ID                   `json:"id"`
	Set3Code              string                  `json:"set-3-code"`
	Set2BibliographicCode optioner.Option[string] `json:"set-2-bibliographic-code,omitzero"`
	Set2TerminologyCode   optioner.Option[string] `json:"set-2-terminology-code,omitzero"`
	Set1Code              optioner.Option[string] `json:"set-1-code,omitzero"`
	Scope                 string                  `json:"scope"`
	Type                  string                  `json:"type"`
	Name                  string                  `json:"name"`
}

// Validate applies the ISO639 rules.
func (this ISO639Dto) Validate() error {
	return ISO639(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ISO639Dto) MarshalJSON() ([]byte, error) {
	type alias ISO639Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO639Dto. The codes are lowercased before they are validated. The receiver
// is unchanged on error or JSON null.
func (this *ISO639Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO639Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ISO639Dto(lowerISO639(ISO639(decoded)))

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ISO639 for this ISO639Dto.
func (this ISO639Dto) ToModel() (ISO639, error) {
	language := ISO639(this)

	if err := language.Validate(); err != nil {
		return ISO639{}, err
	}

	return language, nil
}

// ToDto returns the ISO639Dto for this ISO639.
func (this ISO639) ToDto() ISO639Dto {
	return ISO639Dto(this)
}
