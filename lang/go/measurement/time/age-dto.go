package time

// Source of truth: domain-model/measurement/time/age.md,
// domain-model/global-notes/dto.md

import (
	"encoding/json"
)

// AgeDto is the data transfer object for Age. Age holds no other Entities,
// so AgeDto has the same fields.
type AgeDto struct {
	Name  string    `json:"name"`
	Range YearRange `json:"range"`
}

// Validate applies the Age rules; see Age.Validate.
func (this AgeDto) Validate() error {
	return Age(this).Validate()
}

// MarshalJSON implements json.Marshaler.
func (this AgeDto) MarshalJSON() ([]byte, error) {
	return json.Marshal(Age(this))
}

// UnmarshalJSON implements json.Unmarshaler and validates the decoded AgeDto,
// with the same rules as Age.UnmarshalJSON.
// A JSON null leaves the AgeDto unchanged.
func (this *AgeDto) UnmarshalJSON(data []byte) error {
	if string(data) == "null" {
		return nil
	}

	var age Age

	if err := json.Unmarshal(data, &age); err != nil {
		return err
	}

	*this = AgeDto(age)
	return nil
}

// ToModel returns the validated Age for this AgeDto.
func (this AgeDto) ToModel() (Age, error) {
	age := Age(this)

	if err := age.Validate(); err != nil {
		return Age{}, err
	}

	return age, nil
}

// ToDto returns the AgeDto for this Age.
func (this Age) ToDto() AgeDto {
	return AgeDto(this)
}
