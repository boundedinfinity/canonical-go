package iata

// Source of truth: canonical-entities/docs/specifications/iata/airport-code.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// AirportCodeDto is the data transfer object for AirportCode. It refers to no
// other entity, so the DTO has the same fields and reuses the model's Validate.
type AirportCodeDto struct {
	Id          id.ID  `json:"id"`
	Code        string `json:"code"`
	AirportName string `json:"airport-name"`
}

// Validate applies the AirportCode rules.
func (this AirportCodeDto) Validate() error {
	return AirportCode(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this AirportCodeDto) MarshalJSON() ([]byte, error) {
	type alias AirportCodeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// AirportCodeDto.
func (this *AirportCodeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias AirportCodeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := AirportCodeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated AirportCode for this AirportCodeDto.
func (this AirportCodeDto) ToModel() (AirportCode, error) {
	code := AirportCode(this)

	if err := code.Validate(); err != nil {
		return AirportCode{}, err
	}

	return code, nil
}

// ToDto returns the AirportCodeDto for this AirportCode.
func (this AirportCode) ToDto() AirportCodeDto {
	return AirportCodeDto(this)
}
