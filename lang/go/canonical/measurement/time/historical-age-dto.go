package time

// Source of truth: canonical-entities/docs/measurement/time/historical-age.md,
// docs/global-notes/dto.md

import (
	"encoding/json"

	"github.com/boundedinfinity/canonical-go/lang/go/canonical/id"
)

// HistoricalAgeDto is the data transfer object for HistoricalAge. The age
// refers to no other entity, so the DTO has the same fields, and its Validate
// reuses the model's.
type HistoricalAgeDto struct {
	Id    id.ID     `json:"id"`
	Name  string    `json:"name"`
	Range YearRange `json:"range"`
}

// Validate applies the HistoricalAge rules.
func (this HistoricalAgeDto) Validate() error {
	return HistoricalAge(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this HistoricalAgeDto) MarshalJSON() ([]byte, error) {
	type alias HistoricalAgeDto
	return json.Marshal(alias(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded value.
// The receiver is unchanged on error or JSON null.
func (this *HistoricalAgeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	type alias HistoricalAgeDto
	var decoded alias

	if err := json.Unmarshal(data, &decoded); err != nil {
		return errInvalidHistoricalAgeFn("%w", err)
	}

	dto := HistoricalAgeDto(decoded)

	if err := dto.Validate(); err != nil {
		return err
	}

	*this = dto
	return nil
}

// ToModel returns the validated HistoricalAge for this DTO.
func (this HistoricalAgeDto) ToModel() (HistoricalAge, error) {
	age := HistoricalAge(this)

	if err := age.Validate(); err != nil {
		return HistoricalAge{}, err
	}

	return age, nil
}

// ToDto returns the HistoricalAgeDto for this age.
func (this HistoricalAge) ToDto() HistoricalAgeDto {
	return HistoricalAgeDto(this)
}
