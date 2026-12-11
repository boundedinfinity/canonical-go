package ieee_260_1

// Source of truth: canonical-entities/docs/specifications/ieee/ieee-260-1.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// IEEE2601Dto is the data transfer object for IEEE2601. IEEE2601 holds no
// other Entities, so the DTO has the same fields.
type IEEE2601Dto struct {
	Id       id.ID  `json:"id"`
	Name     string `json:"name"`
	Symbol   string `json:"symbol"`
	Quantity string `json:"quantity"`
}

// Validate applies the IEEE2601 rules; see IEEE2601.Validate.
func (this IEEE2601Dto) Validate() error {
	return IEEE2601(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this IEEE2601Dto) MarshalJSON() ([]byte, error) {
	type alias IEEE2601Dto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// IEEE2601Dto. The receiver is unchanged on error or JSON null.
func (this *IEEE2601Dto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias IEEE2601Dto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := IEEE2601Dto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated IEEE2601 for this IEEE2601Dto.
func (this IEEE2601Dto) ToModel() (IEEE2601, error) {
	unit := IEEE2601(this)

	if err := unit.Validate(); err != nil {
		return IEEE2601{}, err
	}

	return unit, nil
}

// ToDto returns the IEEE2601Dto for this IEEE2601.
func (this IEEE2601) ToDto() IEEE2601Dto {
	return IEEE2601Dto(this)
}
