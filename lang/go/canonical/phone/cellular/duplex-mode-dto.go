package cellular

// Source of truth: canonical-entities/docs/phone/cellular/duplex-mode.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// DuplexModeDto is the data transfer object for DuplexMode. It refers to no
// other entity, so the DTO has the same fields and reuses the model's rules.
// Unlike the model, it serializes as an object, so data files stay readable.
type DuplexModeDto struct {
	Id           id.ID  `json:"id"`
	Abbreviation string `json:"abbreviation"`
	Name         string `json:"name"`
}

// Validate applies the DuplexMode rules.
func (this DuplexModeDto) Validate() error {
	return DuplexMode(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this DuplexModeDto) MarshalJSON() ([]byte, error) {
	type alias DuplexModeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// DuplexModeDto.
func (this *DuplexModeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias DuplexModeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := DuplexModeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated DuplexMode for this DuplexModeDto.
func (this DuplexModeDto) ToModel() (DuplexMode, error) {
	mode := DuplexMode(this)

	if err := mode.Validate(); err != nil {
		return DuplexMode{}, err
	}

	return mode, nil
}

// ToDto returns the DuplexModeDto for this DuplexMode.
func (this DuplexMode) ToDto() DuplexModeDto {
	return DuplexModeDto(this)
}
