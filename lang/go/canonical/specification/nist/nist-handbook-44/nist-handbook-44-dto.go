package nist_handbook_44

// Source of truth: canonical-entities/docs/specifications/nist/nist-handbook-44.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// NISTHandbook44Dto is the data transfer object for NISTHandbook44.
// NISTHandbook44 holds no other Entities, so the DTO has the same fields.
type NISTHandbook44Dto struct {
	Id            id.ID                     `json:"id"`
	Name          string                    `json:"name"`
	Aliases       optioner.Option[[]string] `json:"aliases,omitzero"`
	Abbreviations optioner.Option[[]string] `json:"abbreviations,omitzero"`
	Quantity      string                    `json:"quantity"`
	System        string                    `json:"system"`
	SIValue       optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio       optioner.Option[string]   `json:"si-ratio,omitzero"`
}

// Validate applies the NISTHandbook44 rules; see NISTHandbook44.Validate.
func (this NISTHandbook44Dto) Validate() error {
	return NISTHandbook44(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this NISTHandbook44Dto) MarshalJSON() ([]byte, error) {
	return json.Marshal(NISTHandbook44(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// NISTHandbook44Dto. The receiver is unchanged on error or JSON null.
func (this *NISTHandbook44Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var unit NISTHandbook44
	if err := json.Unmarshal(data, &unit); err != nil {
		return err
	}

	*this = NISTHandbook44Dto(unit)
	return nil
}

// ToModel returns the validated NISTHandbook44 for this NISTHandbook44Dto.
func (this NISTHandbook44Dto) ToModel() (NISTHandbook44, error) {
	unit := NISTHandbook44(this)

	if err := unit.Validate(); err != nil {
		return NISTHandbook44{}, err
	}

	return unit, nil
}

// ToDto returns the NISTHandbook44Dto for this NISTHandbook44.
func (this NISTHandbook44) ToDto() NISTHandbook44Dto {
	return NISTHandbook44Dto(this)
}
