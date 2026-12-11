package iso_3166

// Source of truth: canonical-entities/docs/specifications/iso/iso-3166.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// ISO3166Dto is the data transfer object for ISO3166. ISO 3166-1 refers to no
// other entity, so the DTO has the same fields, and its Validate reuses the
// model's.
type ISO3166Dto struct {
	Id          id.ID                   `json:"id"`
	Alpha2Code  string                  `json:"alpha-2-code"`
	Alpha3Code  string                  `json:"alpha-3-code"`
	NumericCode string                  `json:"numeric-code"`
	ShortName   string                  `json:"short-name"`
	FullName    optioner.Option[string] `json:"full-name,omitzero"`
	Independent bool                    `json:"independent"`
}

// Validate applies the ISO3166 rules.
func (this ISO3166Dto) Validate() error {
	return ISO3166(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this ISO3166Dto) MarshalJSON() ([]byte, error) {
	type alias ISO3166Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// ISO3166Dto. The receiver is unchanged on error or JSON null.
func (this *ISO3166Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias ISO3166Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := ISO3166Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated ISO3166 for this ISO3166Dto.
func (this ISO3166Dto) ToModel() (ISO3166, error) {
	entry := ISO3166(this)

	if err := entry.Validate(); err != nil {
		return ISO3166{}, err
	}

	return entry, nil
}

// ToDto returns the ISO3166Dto for this ISO3166.
func (this ISO3166) ToDto() ISO3166Dto {
	return ISO3166Dto(this)
}
