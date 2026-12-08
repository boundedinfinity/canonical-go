package time

// Source of truth: canonical-entities/docs/measurement/time/time-zone.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/go-commoner/functional/optioner"
)

// TimeZoneDto is the data transfer object for TimeZone. A TimeZone refers to
// no other entity, so the DTO has the same fields, and its Validate reuses the
// model's.
type TimeZoneDto struct {
	Identifier string                  `json:"identifier"`
	Name       optioner.Option[string] `json:"name,omitzero"`
}

// Validate applies the TimeZone rules.
func (this TimeZoneDto) Validate() error {
	return TimeZone(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this TimeZoneDto) MarshalJSON() ([]byte, error) {
	type alias TimeZoneDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded
// TimeZoneDto. The receiver is unchanged on error or JSON null.
func (this *TimeZoneDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias TimeZoneDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidTimeZoneFn("%w", err)
	}

	dto := TimeZoneDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated TimeZone for this TimeZoneDto.
func (this TimeZoneDto) ToModel() (TimeZone, error) {
	zone := TimeZone(this)

	if err := zone.Validate(); err != nil {
		return TimeZone{}, err
	}

	return zone, nil
}

// ToDto returns the TimeZoneDto for this TimeZone.
func (this TimeZone) ToDto() TimeZoneDto {
	return TimeZoneDto(this)
}
