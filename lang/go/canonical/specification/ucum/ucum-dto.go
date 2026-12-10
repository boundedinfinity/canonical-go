package ucum

// Source of truth: canonical-entities/docs/specifications/ucum/ucum.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// UCUMDto is the data transfer object for UCUM. UCUM holds no other Entities,
// so the DTO has the same fields.
type UCUMDto struct {
	Id                  id.ID                     `json:"id"`
	Code                string                    `json:"code"`
	CaseInsensitiveCode string                    `json:"case-insensitive-code"`
	Name                string                    `json:"name"`
	Aliases             optioner.Option[[]string] `json:"aliases,omitzero"`
	PrintSymbol         optioner.Option[string]   `json:"print-symbol,omitzero"`
	Quantity            string                    `json:"quantity"`
	Class               string                    `json:"class"`
	Metric              bool                      `json:"metric"`
	SIValue             optioner.Option[float64]  `json:"si-value,omitzero"`
	SIRatio             optioner.Option[string]   `json:"si-ratio,omitzero"`
	PiMultiple          optioner.Option[bool]     `json:"pi-multiple,omitzero"`
}

// Validate applies the UCUM rules; see UCUM.Validate.
func (this UCUMDto) Validate() error {
	return UCUM(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this UCUMDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(UCUM(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded UCUMDto.
// The receiver is unchanged on error or JSON null.
func (this *UCUMDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var unit UCUM
	if err := json.Unmarshal(data, &unit); err != nil {
		return err
	}

	*this = UCUMDto(unit)
	return nil
}

// ToModel returns the validated UCUM for this UCUMDto.
func (this UCUMDto) ToModel() (UCUM, error) {
	unit := UCUM(this)

	if err := unit.Validate(); err != nil {
		return UCUM{}, err
	}

	return unit, nil
}

// ToDto returns the UCUMDto for this UCUM.
func (this UCUM) ToDto() UCUMDto {
	return UCUMDto(this)
}
