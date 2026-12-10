package icao

// Source of truth: canonical-entities/docs/specifications/icao/location-indicator.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// LocationIndicatorDto is the data transfer object for LocationIndicator. It refers to no
// other entity, so the DTO has the same fields and reuses the model's Validate.
type LocationIndicatorDto struct {
	Id          id.ID  `json:"id"`
	Code        string `json:"code"`
	AirportName string `json:"airport-name"`
}

// Validate applies the LocationIndicator rules.
func (this LocationIndicatorDto) Validate() error {
	return LocationIndicator(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this LocationIndicatorDto) MarshalJSON() ([]byte, error) {
	type alias LocationIndicatorDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// LocationIndicatorDto.
func (this *LocationIndicatorDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias LocationIndicatorDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return err
	}

	dto := LocationIndicatorDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated LocationIndicator for this LocationIndicatorDto.
func (this LocationIndicatorDto) ToModel() (LocationIndicator, error) {
	code := LocationIndicator(this)

	if err := code.Validate(); err != nil {
		return LocationIndicator{}, err
	}

	return code, nil
}

// ToDto returns the LocationIndicatorDto for this LocationIndicator.
func (this LocationIndicator) ToDto() LocationIndicatorDto {
	return LocationIndicatorDto(this)
}
